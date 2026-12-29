package javascript

// net/http over the program's own TCP connections. A server written against
// net/http waits for requests the way a goroutine waits for anything else, and
// a client that talks to a server of the same program can only get its answer
// if that server is allowed to run while the client waits. Both therefore
// speak HTTP/1.1 themselves, on top of the connections of net_tcp_shim.go,
// instead of handing the work to node's http module, whose event loop never
// gets the turn while goroutines can run.

func init() {
	for _, name := range []string{"Serve", "ListenAndServe", "ServerServe", "ServerListenAndServe"} {
		runtimeGeneratorHelpers["go2jsHTTP"+name] = true
	}

	packageVarValues["http.ErrServerClosed"] = "go2jsHTTPErrServerClosed"
	packageVarValues["net/http.ErrServerClosed"] = "go2jsHTTPErrServerClosed"
	packageVarTypes["http.ErrServerClosed"] = "error"
	packageVarTypes["net/http.ErrServerClosed"] = "error"
}

func netHTTPServeRuntimeSource() string {
	return /* js */ `
var go2jsHTTPServerClosedError = null;

// go2jsHTTPErrServerClosed is the one value a server answers with after it was
// closed on purpose, which a program compares against rather than reports.
function go2jsHTTPErrServerClosed() {
	if (go2jsHTTPServerClosedError === null) {
		go2jsHTTPServerClosedError = go2jsNameError(new Error("http: Server closed"), "*errors.errorString");
	}

	return go2jsHTTPServerClosedError;
}

// go2jsHTTPReadHead reads from a connection until the blank line that ends the
// head of a message is in hand. What comes after it stays in the pending buffer,
// since it belongs to the body or to the next message. It answers null when
// the connection ended before any head arrived.
function* go2jsHTTPReadHead(conn, state) {
	const chunk = new Array(8192).fill(0);

	for (;;) {
		const at = state.pending.indexOf("\r\n\r\n");

		if (at !== -1) {
			const head = state.pending.subarray(0, at).toString("latin1");

			state.pending = state.pending.subarray(at + 4);

			return head;
		}

		const result = yield* go2jsCallMethodGen(conn, "Read", chunk);
		const count = Number(result[0]) || 0;

		if (count > 0) {
			state.pending = Buffer.concat([state.pending, Buffer.from(chunk.slice(0, count))]);
		}

		if (result[1] !== null && result[1] !== undefined) {
			return null;
		}
	}
}

// go2jsHTTPReadMore takes one more read from the connection into the pending
// bytes, and says whether the connection is still there to be read from.
function* go2jsHTTPReadMore(conn, state) {
	const chunk = new Array(8192).fill(0);
	const result = yield* go2jsCallMethodGen(conn, "Read", chunk);
	const count = Number(result[0]) || 0;

	if (count > 0) {
		state.pending = Buffer.concat([state.pending, Buffer.from(chunk.slice(0, count))]);
	}

	return count > 0 || (result[1] === null || result[1] === undefined);
}

function go2jsHTTPParseHeaders(lines) {
	const headers = {};

	for (const line of lines) {
		const colon = line.indexOf(":");

		if (colon <= 0) {
			continue;
		}

		const name = line.slice(0, colon).trim().toLowerCase();
		const value = line.slice(colon + 1).trim();

		if (headers[name] === undefined) {
			headers[name] = value;
		} else if (Array.isArray(headers[name])) {
			headers[name].push(value);
		} else {
			headers[name] = [headers[name], value];
		}
	}

	return headers;
}

// go2jsHTTPDecodeChunked reads the pieces of a chunked body out of the pending
// bytes when they are all there. It answers null while some are missing.
function go2jsHTTPDecodeChunked(buffer) {
	const parts = [];
	let at = 0;

	for (;;) {
		const eol = buffer.indexOf("\r\n", at);

		if (eol === -1) {
			return null;
		}

		const size = parseInt(buffer.subarray(at, eol).toString("latin1").split(";")[0].trim(), 16);

		if (Number.isNaN(size)) {
			return { body: Buffer.concat(parts), used: eol + 2, broken: true };
		}

		at = eol + 2;

		if (size === 0) {
			const end = buffer.indexOf("\r\n", at);

			if (end === -1) {
				return null;
			}

			return { body: Buffer.concat(parts), used: end + 2 };
		}

		if (buffer.length < at + size + 2) {
			return null;
		}

		parts.push(buffer.subarray(at, at + size));
		at += size + 2;
	}
}

// go2jsHTTPReadBody takes the body that follows a head: a declared length, a
// chunked one, or (when the message may run to the end of the connection) all
// that arrives.
function* go2jsHTTPReadBody(conn, state, headers, untilClose) {
	const encoding = String(headers["transfer-encoding"] || "").toLowerCase();

	if (encoding.indexOf("chunked") !== -1) {
		for (;;) {
			const decoded = go2jsHTTPDecodeChunked(state.pending);

			if (decoded !== null) {
				state.pending = state.pending.subarray(decoded.used);

				return decoded.body;
			}

			if (!(yield* go2jsHTTPReadMore(conn, state))) {
				return Buffer.concat([]);
			}
		}
	}

	if (headers["content-length"] !== undefined) {
		const wanted = Number(Array.isArray(headers["content-length"]) ? headers["content-length"][0] : headers["content-length"]) || 0;

		while (state.pending.length < wanted) {
			if (!(yield* go2jsHTTPReadMore(conn, state))) {
				break;
			}
		}

		const body = state.pending.subarray(0, wanted);

		state.pending = state.pending.subarray(Math.min(wanted, state.pending.length));

		return body;
	}

	if (untilClose) {
		while (yield* go2jsHTTPReadMore(conn, state)) {
			// everything up to the end of the connection is the body
			if (state.ended) {
				break;
			}
		}

		const body = state.pending;

		state.pending = Buffer.concat([]);

		return body;
	}

	return Buffer.concat([]);
}

function go2jsHTTPHeaderLines(headers) {
	const lines = [];

	for (const name of Object.keys(headers)) {
		const values = Array.isArray(headers[name]) ? headers[name] : [headers[name]];
		const shown = go2jsHTTPHeaderKey(name);

		for (const value of values) {
			lines.push(shown + ": " + value);
		}
	}

	return lines;
}

// go2jsHTTPServeConn answers the requests that arrive on one connection, one
// after the other, until the client leaves or asks for the connection to close.
function* go2jsHTTPServeConn(conn, handler, server) {
	const state = { pending: Buffer.concat([]) };
	const remote = (() => {
		try {
			return String(conn.RemoteAddr().String());
		} catch (err) {
			return "";
		}
	})();

	try {
		for (;;) {
			const head = yield* go2jsHTTPReadHead(conn, state);

			if (head === null) {
				return;
			}

			const lines = head.split("\r\n");
			const parts = lines[0].split(" ");

			if (parts.length < 3 || parts[2].indexOf("HTTP/") !== 0) {
				const text = "HTTP/1.1 400 Bad Request\r\nContent-Type: text/plain; charset=utf-8\r\nConnection: close\r\n\r\n400 Bad Request";

				conn.Write(Array.from(Buffer.from(text)));

				return;
			}

			const headers = go2jsHTTPParseHeaders(lines.slice(1));

			if (String(headers.expect || "").toLowerCase() === "100-continue") {
				conn.Write(Array.from(Buffer.from("HTTP/1.1 100 Continue\r\n\r\n")));
			}

			const body = yield* go2jsHTTPReadBody(conn, state, headers, false);
			const method = parts[0];
			const wantsClose = String(headers.connection || "").toLowerCase() === "close" || parts[2] === "HTTP/1.0";
			const incoming = {
				url: parts[1],
				method: method,
				headers: headers,
				socket: { remoteAddress: remote.slice(0, remote.lastIndexOf(":")) },
				__go2js_body: body
			};
			const outgoing = {
				statusCode: 200,
				fields: {},
				payload: null,
				setHeader: function(name, value) { this.fields[name.toLowerCase()] = value; },
				end: function(data) { this.payload = data; }
			};

			try {
				go2jsHTTPAnswer(handler, incoming, outgoing);
			} catch (thrown) {
				// the way net/http treats a handler that panics: say so, and
				// drop the connection without an answer.
				const text = thrown !== null && thrown !== undefined && thrown.message !== undefined ? thrown.message : String(thrown);

				process.stderr.write("http: panic serving " + remote + ": " + text + "\n");

				return;
			}

			const payload = outgoing.payload === null ? Buffer.concat([]) : outgoing.payload;
			const code = outgoing.statusCode;
			const bodiless = method === "HEAD" || code === 204 || code === 304 || (code >= 100 && code < 200);
			const fields = outgoing.fields;

			if (fields["content-type"] === undefined && payload.length > 0 && !bodiless) {
				fields["content-type"] = go2jsHTTPSniff(payload);
			}

			if (fields["date"] === undefined) {
				fields["date"] = new Date().toUTCString();
			}

			// An answer that did not name its length and grew past what net/http
			// holds back before it starts to send goes out in chunks.
			let wirePayload = payload;

			if (fields["content-length"] === undefined && fields["transfer-encoding"] === undefined && code !== 204 && code !== 304) {
				if (payload.length > 2048 && !bodiless) {
					fields["transfer-encoding"] = "chunked";
					wirePayload = Buffer.concat([Buffer.from(payload.length.toString(16) + "\r\n"), payload, Buffer.from("\r\n0\r\n\r\n")]);
				} else {
					fields["content-length"] = String(payload.length);
				}
			}

			if (wantsClose) {
				fields["connection"] = "close";
			}

			const answer = "HTTP/1.1 " + code + " " + go2jsHTTPStatusText(code) + "\r\n" + go2jsHTTPHeaderLines(fields).join("\r\n") + "\r\n\r\n";
			const wire = bodiless ? Buffer.from(answer, "latin1") : Buffer.concat([Buffer.from(answer, "latin1"), wirePayload]);

			conn.Write(Array.from(wire));

			if (wantsClose) {
				return;
			}
		}
	} finally {
		conn.Close();
	}
}

// go2jsHTTPSniff names the type of a body the handler gave none for, the way
// net/http looks at its first bytes: markup, plain text, or something else.
function go2jsHTTPSniff(payload) {
	const head = payload.subarray(0, 512).toString("latin1").trimStart().toLowerCase();

	if (head.startsWith("<!doctype html") || head.startsWith("<html") || head.startsWith("<head") || head.startsWith("<body") || head.startsWith("<p>") || head.startsWith("<h1")) {
		return "text/html; charset=utf-8";
	}

	if (head.startsWith("<?xml")) {
		return "text/xml; charset=utf-8";
	}

	if (head.startsWith("%pdf-")) {
		return "application/pdf";
	}

	if (payload[0] === 0x89 && payload[1] === 0x50 && payload[2] === 0x4e && payload[3] === 0x47) {
		return "image/png";
	}

	if (payload[0] === 0xff && payload[1] === 0xd8 && payload[2] === 0xff) {
		return "image/jpeg";
	}

	if (head.startsWith("gif8")) {
		return "image/gif";
	}

	for (let i = 0; i < Math.min(payload.length, 512); i++) {
		const byte = payload[i];

		if (byte < 0x09 || (byte > 0x0d && byte < 0x20 && byte !== 0x1b)) {
			return "application/octet-stream";
		}
	}

	return "text/plain; charset=utf-8";
}

// go2jsHTTPServe takes connections from a listener and answers each in a
// goroutine of its own, for as long as the listener lasts. What it comes back
// with is what ended it.
function* go2jsHTTPServe(listener, handler, server) {
	for (;;) {
		const accepted = yield* go2jsInterfaceCall(listener, "Accept");

		if (accepted[1] !== null && accepted[1] !== undefined) {
			if (server !== undefined && server !== null && server.__go2js_closed === true) {
				return go2jsHTTPErrServerClosed();
			}

			return accepted[1];
		}

		const conn = accepted[0];

		go2jsStart(go2jsHTTPServeConn(conn, handler, server));
	}
}

function* go2jsHTTPServerServe(server, listener) {
	if (server !== null && server !== undefined) {
		server.__go2js_listeners.push({ close: function() { listener.Close(); } });
	}

	return yield* go2jsHTTPServe(listener, server === null || server === undefined ? null : server.Handler, server);
}

function* go2jsHTTPListenAndServe(addr, handler) {
	const text = String(addr === null || addr === undefined || addr === "" ? ":80" : addr);
	const opened = yield* go2jsNetListen("tcp", text);

	if (opened[1] !== null) {
		return opened[1];
	}

	return yield* go2jsHTTPServe(opened[0], handler, null);
}

function* go2jsHTTPServerListenAndServe(server, handler) {
	const text = String(server === null || server === undefined || server.Addr === "" ? ":80" : server.Addr);
	const opened = yield* go2jsNetListen("tcp", text);

	if (opened[1] !== null) {
		return opened[1];
	}

	server.__go2js_listeners.push({ close: function() { opened[0].Close(); } });

	return yield* go2jsHTTPServe(opened[0], handler === undefined ? server.Handler : handler, server);
}

function go2jsHTTPServerShutdown(server, ctx) {
	return go2jsHTTPServerClose(server);
}

// A request to a server of this machine is carried out over the program's own
// connections, so that a server in the same program gets to run while the
// client waits for it. Anything else goes the way it always went.
function go2jsHTTPIsLocal(url) {
	const match = /^http:\/\/(localhost|127\.\d+\.\d+\.\d+|\[::1\])(?::\d+)?(?:[\/?#]|$)/i.exec(String(url));

	return match !== null;
}

function* go2jsHTTPNetCall(method, url, header, body) {
	const target = new URL(String(url));
	const host = target.hostname.replace(/^\[|\]$/g, "");
	const dialed = yield* go2jsNetDial("tcp", go2jsNetJoinHostPort(host, target.port === "" ? "80" : target.port));
	const op = String(method).toUpperCase() === "HEAD" ? "Head" : "Get";

	if (dialed[1] !== null) {
		return [null, go2jsHTTPNewError(op, url, String(dialed[1].message).replace(/^dial tcp /, "dial tcp "))];
	}

	const conn = dialed[0];
	const payload = body === undefined || body === null ? Buffer.concat([]) : Buffer.from(body);
	const fields = Object.assign({ "user-agent": "Go-http-client/1.1" }, go2jsHTTPHeaderPlain(header));

	fields.host = fields.host === undefined ? target.host : fields.host;
	fields.connection = "close";

	if (payload.length > 0 || /^(POST|PUT|PATCH)$/i.test(String(method))) {
		fields["content-length"] = String(payload.length);
	}

	const lines = go2jsHTTPHeaderLines(fields);
	const request = String(method).toUpperCase() + " " + (target.pathname === "" ? "/" : target.pathname) + target.search + " HTTP/1.1\r\n" + lines.join("\r\n") + "\r\n\r\n";

	conn.Write(Array.from(Buffer.concat([Buffer.from(request, "latin1"), payload])));

	const state = { pending: Buffer.concat([]) };
	const head = yield* go2jsHTTPReadHead(conn, state);

	if (head === null) {
		conn.Close();

		return [null, go2jsHTTPNewError(op, url, "EOF")];
	}

	const rows = head.split("\r\n");
	const status = /^HTTP\/(\d)\.(\d) (\d+) ?(.*)$/.exec(rows[0]);

	if (status === null) {
		conn.Close();

		return [null, go2jsHTTPNewError(op, url, "malformed HTTP response " + JSON.stringify(rows[0]))];
	}

	const headers = go2jsHTTPParseHeaders(rows.slice(1));
	const code = Number(status[3]);
	const bodiless = String(method).toUpperCase() === "HEAD" || code === 204 || code === 304 || (code >= 100 && code < 200);
	const data = bodiless ? Buffer.concat([]) : yield* go2jsHTTPReadBody(conn, state, headers, true);
	const shown = go2jsHTTPHeader();

	for (const name of Object.keys(headers)) {
		for (const one of Array.isArray(headers[name]) ? headers[name] : [headers[name]]) {
			shown.Add(name, one);
		}
	}

	conn.Close();

	return [{
		Status: status[3] + " " + status[4],
		StatusCode: code,
		Proto: "HTTP/" + status[1] + "." + status[2],
		ProtoMajor: Number(status[1]),
		ProtoMinor: Number(status[2]),
		Header: shown,
		Body: go2jsHTTPBody(data),
		ContentLength: headers["content-length"] === undefined ? -1 : data.length,
		Request: null,
		Uncompressed: false,
		TransferEncoding: String(headers["transfer-encoding"] || "").indexOf("chunked") !== -1 ? ["chunked"] : null,
		Trailer: go2jsHTTPHeader(),
		Close: true
	}, null];
}
`
}
