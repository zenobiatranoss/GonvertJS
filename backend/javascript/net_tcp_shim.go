package javascript

// A real TCP net package. Node's sockets are driven by its event loop, and the
// scheduler here never gives the loop back while goroutines can run, so the
// sockets live in a worker thread instead. The program talks to that thread
// through a message port it can read without waiting for the loop, and a
// goroutine that needs a socket to do something polls the port, handing the
// turn to the others between looks. Nothing but the goroutine in question ever
// waits.

func init() {
	if stdlibFuncMaps["net"] == nil {
		stdlibFuncMaps["net"] = map[string]string{}
	}

	if supportedStdlibPackages["net"] == nil {
		supportedStdlibPackages["net"] = map[string]bool{}
	}

	for name, helper := range map[string]string{
		"Listen":         "go2jsNetListen",
		"Dial":           "go2jsNetDial",
		"DialTimeout":    "go2jsNetDialTimeout",
		"JoinHostPort":   "go2jsNetJoinHostPort",
		"SplitHostPort":  "go2jsNetSplitHostPort",
		"ResolveTCPAddr": "go2jsNetResolveTCPAddr",
		"DialTCP":        "go2jsNetDialTCP",
		"ListenTCP":      "go2jsNetListenTCP",
	} {
		stdlibFuncMaps["net"][name] = helper
		supportedStdlibPackages["net"][name] = true
	}

	for _, name := range []string{"Dial", "DialTimeout", "Listen", "DialTCP", "ListenTCP"} {
		runtimeGeneratorHelpers["go2jsNet"+name] = true
	}

	for _, key := range []string{"net.Conn", "net.Listener", "net.Addr", "net.TCPConn", "net.TCPListener", "net.TCPAddr", "net.Error", "net.OpError"} {
		reportOnlyTypes[key] = ""
	}

	packageVarValues["net.ErrClosed"] = `go2jsNetErrClosed`
	packageVarTypes["net.ErrClosed"] = "error"
}

func netTCPRuntimeSource() string {
	return /* js */ `
// go2jsNetWorkerMain is what the worker thread runs. It owns every socket and
// reports what happens to them, and does what it is asked, nothing more.
function go2jsNetWorkerMain() {
	const threads = require("worker_threads");
	const net = require("net");
	const port = threads.workerData.port;
	const sockets = new Map();
	const servers = new Map();
	let serial = 0;

	function send(message) {
		port.postMessage(message);
	}

	function addressOf(host, number, family) {
		return { host: host, port: number, family: family };
	}

	function hook(id, socket) {
		sockets.set(id, socket);
		socket.setNoDelay(true);

		socket.on("data", (data) => send({ ev: "data", id: id, data: new Uint8Array(data) }));
		socket.on("end", () => send({ ev: "end", id: id }));
		socket.on("close", () => {
			sockets.delete(id);
			send({ ev: "closed", id: id });
		});
		socket.on("error", (e) => send({ ev: "error", id: id, code: e.code, message: e.message }));
	}

	function ends(socket) {
		return {
			local: addressOf(socket.localAddress, socket.localPort, socket.localFamily),
			remote: addressOf(socket.remoteAddress, socket.remotePort, socket.remoteFamily)
		};
	}

	port.on("message", (m) => {
		if (m.op === "listen") {
			const server = net.createServer({ allowHalfOpen: true }, (socket) => {
				serial++;
				const id = "w" + serial;
				hook(id, socket);
				send(Object.assign({ ev: "accepted", id: id, listener: m.id }, ends(socket)));
			});
			servers.set(m.id, server);
			server.on("error", (e) => send({ ev: "lerror", id: m.id, code: e.code, message: e.message }));
			server.listen({ host: m.host || undefined, port: m.port }, () => {
				const a = server.address();
				send({ ev: "listening", id: m.id, address: addressOf(a.address, a.port, a.family) });
			});
		} else if (m.op === "dial") {
			const socket = net.connect({ host: m.host, port: m.port, allowHalfOpen: true });
			hook(m.id, socket);
			socket.on("connect", () => send(Object.assign({ ev: "connected", id: m.id }, ends(socket))));
		} else if (m.op === "write") {
			const socket = sockets.get(m.id);
			if (socket) {
				socket.write(Buffer.from(m.data));
			}
		} else if (m.op === "end") {
			const socket = sockets.get(m.id);
			if (socket) {
				socket.end();
			}
		} else if (m.op === "close") {
			const socket = sockets.get(m.id);
			if (socket) {
				socket.end(() => socket.destroy());
			}
		} else if (m.op === "lclose") {
			const server = servers.get(m.id);
			if (server) {
				server.close(() => send({ ev: "lclosed", id: m.id }));
			}
		}
	});
}

var go2jsNetState = null;

function go2jsNetBoot() {
	if (go2jsNetState !== null) {
		return go2jsNetState;
	}

	const threads = require("worker_threads");
	const channel = new threads.MessageChannel();
	const worker = new threads.Worker("(" + go2jsNetWorkerMain.toString() + ")()", {
		eval: true,
		workerData: { port: channel.port2 },
		transferList: [channel.port2]
	});

	worker.unref();
	channel.port1.unref();

	go2jsNetState = {
		worker: worker,
		port: channel.port1,
		receive: threads.receiveMessageOnPort,
		things: new Map(),
		next: 1,
		sleeper: new Int32Array(new SharedArrayBuffer(4))
	};

	return go2jsNetState;
}

function go2jsNetError(text, name) {
	const err = go2jsNameError(new Error(text), name === undefined ? "*net.OpError" : name);

	// net.Error is what a program asks an error to be when it wants to know
	// whether the wait ran out, and none of these ever do on their own.
	err.Timeout = function() { return /i\/o timeout/.test(text); };
	err.Temporary = function() { return false; };
	err.Error = function() { return text; };

	return err;
}

var go2jsNetClosedError = null;

function go2jsNetErrClosed() {
	if (go2jsNetClosedError === null) {
		go2jsNetClosedError = go2jsNameError(new Error("use of closed network connection"), "*errors.errorString");
	}

	return go2jsNetClosedError;
}

function go2jsNetReason(code, message) {
	switch (code) {
		case "ECONNREFUSED": return "connect: connection refused";
		case "EADDRINUSE": return "bind: address already in use";
		case "EACCES": return "bind: permission denied";
		case "ECONNRESET": return "read: connection reset by peer";
		case "EPIPE": return "write: broken pipe";
		case "ENOTFOUND": return "lookup: no such host";
		case "ETIMEDOUT": return "i/o timeout";
		default: return String(message);
	}
}

function go2jsNetDispatch(m) {
	const state = go2jsNetState;
	const thing = state.things.get(m.id);

	if (m.ev === "accepted") {
		const listener = state.things.get(m.listener);
		const conn = go2jsNetMakeConn(m.id, m.local, m.remote);

		conn.ready = true;
		state.things.set(m.id, conn);

		if (listener !== undefined) {
			listener.queue.push(conn);
		}

		return;
	}

	if (thing === undefined) {
		return;
	}

	switch (m.ev) {
		case "listening":
			thing.ready = true;
			thing.address = m.address;
			break;
		case "lerror":
			thing.failure = go2jsNetReason(m.code, m.message);
			break;
		case "lclosed":
			thing.closed = true;
			break;
		case "connected":
			thing.ready = true;
			thing.local = m.local;
			thing.remote = m.remote;
			break;
		case "data":
			thing.chunks.push(m.data);
			break;
		case "end":
			thing.eof = true;
			break;
		case "closed":
			thing.eof = true;
			thing.gone = true;
			break;
		case "error":
			thing.failure = go2jsNetReason(m.code, m.message);
			thing.code = m.code;
			break;
	}
}

function go2jsNetPump() {
	const state = go2jsNetState;

	if (state === null) {
		return;
	}

	for (;;) {
		const received = state.receive(state.port);

		if (received === undefined) {
			return;
		}

		go2jsNetDispatch(received.message);
	}
}

// go2jsNetWait lets the other goroutines run until the test says the socket
// has something to report. When nobody else is ready it sleeps a moment
// rather than spinning, since a message from the worker is all it is waiting for.
function* go2jsNetWait(test) {
	for (;;) {
		go2jsNetPump();

		if (test()) {
			return;
		}

		if (go2jsReady.length === 0) {
			Atomics.wait(go2jsNetState.sleeper, 0, 0, 1);
		}

		yield go2jsPreemptMark;
	}
}

function go2jsNetAddr(end) {
	const text = end.family === "IPv6" ? "[" + end.host + "]:" + end.port : end.host + ":" + end.port;

	return {
		__go2js_type: "*net.TCPAddr",
		Port: end.port,
		IP: go2jsNetParseIP(end.host),
		Zone: "",
		String: function() { return text; },
		Network: function() { return "tcp"; }
	};
}

function go2jsNetMakeConn(id, local, remote) {
	const conn = {
		__go2js_type: "*net.TCPConn",
		id: id,
		chunks: [],
		eof: false,
		gone: false,
		failure: null,
		ready: false,
		local: local,
		remote: remote,
		closedHere: false,
		readDeadline: 0,
		writeDeadline: 0
	};

	// A deadline is held as the moment it falls, in milliseconds, and nothing
	// at all (the zero time) is no deadline.
	function deadlineOf(t) {
		if (t === null || t === undefined || typeof t.IsZero !== "function" || t.IsZero()) {
			return 0;
		}

		return t.value.getTime();
	}

	function timedOut(verb, deadline) {
		return deadline > 0 && Date.now() >= deadline;
	}

	function timeoutError(verb) {
		return go2jsNetError(verb + " tcp " + go2jsNetAddr(conn.local).String() + "->" + go2jsNetAddr(conn.remote).String() + ": i/o timeout");
	}

	conn.Read = function*(p) {
		const size = go2jsLen(p);

		if (conn.closedHere) {
			return [0, go2jsNetErrClosed()];
		}

		if (size === 0) {
			return [0, null];
		}

		// data already waiting is read even when the deadline has passed, the
		// way a socket hands over what it has before it reports the time out
		yield* go2jsNetWait(() => conn.chunks.length > 0 || conn.eof || conn.failure !== null || conn.closedHere || timedOut("read", conn.readDeadline));

		if (conn.closedHere) {
			return [0, go2jsNetErrClosed()];
		}

		if (conn.chunks.length === 0 && !conn.eof && conn.failure === null) {
			return [0, timeoutError("read")];
		}

		if (conn.chunks.length > 0) {
			const chunk = conn.chunks[0];
			const count = Math.min(size, chunk.length);

			for (let i = 0; i < count; i++) {
				p[i] = chunk[i];
			}

			if (count === chunk.length) {
				conn.chunks.shift();
			} else {
				conn.chunks[0] = chunk.subarray(count);
			}

			return [count, null];
		}

		if (conn.failure !== null) {
			return [0, go2jsNetError("read tcp " + go2jsNetAddr(conn.local).String() + "->" + go2jsNetAddr(conn.remote).String() + ": " + conn.failure)];
		}

		return [0, go2jsIOEOF()];
	};

	conn.Write = function(p) {
		const list = go2jsSliceList(p);

		if (conn.closedHere) {
			return [0, go2jsNetErrClosed()];
		}

		if (conn.failure !== null || conn.gone) {
			return [0, go2jsNetError("write tcp " + go2jsNetAddr(conn.local).String() + "->" + go2jsNetAddr(conn.remote).String() + ": write: broken pipe")];
		}

		go2jsNetState.port.postMessage({ op: "write", id: id, data: Uint8Array.from(list) });

		return [list.length, null];
	};

	conn.Close = function() {
		if (conn.closedHere) {
			return go2jsNetErrClosed();
		}

		conn.closedHere = true;
		go2jsNetState.port.postMessage({ op: "close", id: id });

		return null;
	};

	conn.CloseWrite = function() {
		go2jsNetState.port.postMessage({ op: "end", id: id });

		return null;
	};

	conn.CloseRead = function() {
		return null;
	};

	conn.LocalAddr = function() { return go2jsNetAddr(conn.local); };
	conn.RemoteAddr = function() { return go2jsNetAddr(conn.remote); };
	conn.SetDeadline = function(t) {
		conn.readDeadline = deadlineOf(t);
		conn.writeDeadline = conn.readDeadline;

		return null;
	};
	conn.SetReadDeadline = function(t) {
		conn.readDeadline = deadlineOf(t);

		return null;
	};
	conn.SetWriteDeadline = function(t) {
		conn.writeDeadline = deadlineOf(t);

		return null;
	};
	conn.SetKeepAlive = function() { return null; };
	conn.SetNoDelay = function() { return null; };

	return conn;
}

function go2jsNetSplitAddress(address) {
	const text = String(address);
	const colon = text.lastIndexOf(":");

	if (colon === -1) {
		return { host: text, port: 0 };
	}

	let host = text.slice(0, colon);

	if (host.startsWith("[") && host.endsWith("]")) {
		host = host.slice(1, -1);
	}

	return { host: host, port: Number(text.slice(colon + 1)) || 0 };
}

function* go2jsNetListen(network, address) {
	const state = go2jsNetBoot();
	const where = go2jsNetSplitAddress(address);
	const id = "m" + state.next++;
	const listener = { __go2js_type: "*net.TCPListener", id: id, queue: [], ready: false, failure: null, closed: false, address: null, closedHere: false };

	state.things.set(id, listener);
	state.port.postMessage({ op: "listen", id: id, host: where.host, port: where.port });

	yield* go2jsNetWait(() => listener.ready || listener.failure !== null);

	if (listener.failure !== null) {
		state.things.delete(id);

		return [null, go2jsNetError("listen " + network + " " + address + ": " + listener.failure)];
	}

	listener.Accept = function*() {
		yield* go2jsNetWait(() => listener.queue.length > 0 || listener.closedHere);

		if (listener.closedHere) {
			return [null, go2jsNetError("accept " + network + " " + go2jsNetAddr(listener.address).String() + ": use of closed network connection")];
		}

		return [listener.queue.shift(), null];
	};

	listener.AcceptTCP = listener.Accept;

	listener.Close = function() {
		if (listener.closedHere) {
			return go2jsNetErrClosed();
		}

		listener.closedHere = true;
		state.port.postMessage({ op: "lclose", id: id });

		return null;
	};

	listener.Addr = function() {
		return go2jsNetAddr(listener.address);
	};

	return [listener, null];
}

function* go2jsNetDial(network, address) {
	const state = go2jsNetBoot();
	const where = go2jsNetSplitAddress(address);
	const id = "d" + state.next++;
	const dialing = { id: id, chunks: [], eof: false, gone: false, failure: null, ready: false };

	state.things.set(id, dialing);
	state.port.postMessage({ op: "dial", id: id, host: where.host || "localhost", port: where.port });

	yield* go2jsNetWait(() => dialing.ready || dialing.failure !== null);

	if (dialing.failure !== null) {
		state.things.delete(id);

		return [null, go2jsNetError("dial " + network + " " + address + ": " + dialing.failure)];
	}

	const conn = go2jsNetMakeConn(id, dialing.local, dialing.remote);

	// what arrived while the connection was being made belongs to it
	conn.chunks = dialing.chunks;
	conn.eof = dialing.eof;
	conn.ready = true;
	state.things.set(id, conn);

	return [conn, null];
}

function* go2jsNetDialTimeout(network, address, timeout) {
	return yield* go2jsNetDial(network, address);
}

// A TCPAddr is only a place to be; what the program builds with one is handed
// back to Dial or Listen as the text it prints as, so no more than that is kept.
function go2jsNetResolveTCPAddr(network, address) {
	const where = go2jsNetSplitAddress(address);

	if (where.port === undefined || Number.isNaN(where.port)) {
		return [null, go2jsNetError("address " + address + ": missing port in address", "*net.AddrError")];
	}

	return [go2jsNetAddr({ host: where.host, port: where.port, family: "IPv4" }), null];
}

function* go2jsNetDialTCP(network, local, remote) {
	if (remote === null || remote === undefined) {
		return [null, go2jsNetError("dial " + network + ": missing address", "*net.OpError")];
	}

	return yield* go2jsNetDial(network, remote.String());
}

function* go2jsNetListenTCP(network, local) {
	return yield* go2jsNetListen(network, local === null || local === undefined ? ":0" : local.String());
}

function go2jsNetJoinHostPort(host, port) {
	const text = String(host);

	return (text.indexOf(":") !== -1 ? "[" + text + "]" : text) + ":" + port;
}

function go2jsNetSplitHostPort(address) {
	const text = String(address);
	const colon = text.lastIndexOf(":");

	if (colon === -1) {
		return ["", "", go2jsNetError("address " + text + ": missing port in address", "*net.AddrError")];
	}

	let host = text.slice(0, colon);

	if (host.startsWith("[") && host.endsWith("]")) {
		host = host.slice(1, -1);
	}

	return [host, text.slice(colon + 1), null];
}
`
}
