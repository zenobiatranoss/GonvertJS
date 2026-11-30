package javascript

// The rest of the os package is the part that reaches the world around the
// program: the environment, the identity of the running process, and the errors
// that say what a call was doing when it failed. A JavaScript program has no
// operating system process of Go's shape, so the calls that would make one keep
// Go's signature and say plainly when the work cannot be done.

func init() {
	for name, value := range map[string]string{
		"os.File":         "go2jsOSFileZero",
		"os.LinkError":    "go2jsOSLinkErrorValue",
		"os.ProcAttr":     "go2jsOSProcAttrValue",
		"os.Process":      "go2jsOSProcessValue",
		"os.ProcessState": "go2jsOSProcessStateValue",
		"os.Root":         "go2jsOSRootValue",
		"os.SyscallError": "go2jsOSSyscallErrorValue",
		"os.PathError":    "go2jsFSPathErrorZero",
	} {
		packageTypes[name] = value
	}

	for _, name := range []string{"os.DirEntry", "os.FileInfo", "os.FileMode", "os.Signal"} {
		reportOnlyTypes[name] = ""
	}

	for name, value := range map[string]string{
		"os.SEEK_SET": "0",
		"os.SEEK_CUR": "1",
		"os.SEEK_END": "2",
	} {
		packageConstants[name] = value
	}

	for name, message := range map[string]string{
		"os.ErrInvalid":     "invalid argument",
		"os.ErrNoDeadline":  "file type does not support deadline",
		"os.ErrProcessDone": "os: process already finished",
	} {
		packageVarValues[name] = `go2jsSentinelError("` + message + `")`
		packageVarTypes[name] = "error"
	}

	for key, helper := range map[string]string{
		"os.LinkError.Error":       "go2jsOSLinkErrorText",
		"os.LinkError.Unwrap":      "go2jsOSLinkErrorCause",
		"os.SyscallError.Error":    "go2jsOSSyscallErrorText",
		"os.SyscallError.Timeout":  "go2jsOSSyscallErrorTimeout",
		"os.SyscallError.Unwrap":   "go2jsOSSyscallErrorCause",
		"os.Process.Kill":          "go2jsOSProcessKill",
		"os.Process.Release":       "go2jsOSProcessRelease",
		"os.Process.Signal":        "go2jsOSProcessSignal",
		"os.ProcessState.ExitCode": "go2jsOSProcessStateExitCode",
		"os.ProcessState.Exited":   "go2jsOSProcessStateExited",
		"os.ProcessState.Pid":      "go2jsOSProcessStatePid",
		"os.ProcessState.String":   "go2jsOSProcessStateString",
		"os.ProcessState.Success":  "go2jsOSProcessStateSuccess",
		"os.ProcessState.Sys":      "go2jsOSProcessStateSys",
		"os.ProcessState.SysUsage": "go2jsOSProcessStateSysUsage",
		"os.Root.Close":            "go2jsOSRootClose",
		"os.Root.FS":               "go2jsOSRootFS",
		"os.Root.Name":             "go2jsOSRootName",
	} {
		shimValueMethods[key] = helper
	}
}

func osMoreRuntimeSource() string {
	return `
function go2jsOSFileZero() {
	return {
		__go2js_osfile: false,
		fd: -1,
		path: "",
		closed: true,
		position: 0,
		append: false,
	};
}

function go2jsOSLinkErrorValue() {
	return {
		__go2js_type: "*os.LinkError",
		Op: "",
		Old: "",
		New: "",
		Err: null,
	};
}

function go2jsOSSyscallErrorValue() {
	return {
		__go2js_type: "*os.SyscallError",
		Syscall: "",
		Err: null,
	};
}

function go2jsOSProcAttrValue() {
	return {Dir: "", Env: null, Files: null, Sys: null};
}

function go2jsOSProcessValue() {
	return {__go2js_type: "*os.Process", Pid: 0};
}

function go2jsOSProcessStateValue() {
	return {
		__go2js_type: "*os.ProcessState",
		code: 0,
		pid: 0,
		exited: false,
		success: false,
	};
}

function go2jsOSRootValue() {
	return {__go2js_type: "*os.Root", path: ""};
}

function go2jsOSErrorValue(value) {
	return typeof go2jsUnwrap === "function" ? go2jsUnwrap(value) : value;
}

function go2jsOSLinkErrorText(value) {
	const held = go2jsOSErrorValue(value);

	if (held === null || held === undefined) return "";
	return String(held.Op) + " " + String(held.Old) + " " + String(held.New) + ": " + go2jsErrorMessage(held.Err);
}

function go2jsOSLinkErrorCause(value) {
	const held = go2jsOSErrorValue(value);
	return held === null || held === undefined ? null : held.Err;
}

function go2jsOSSyscallErrorText(value) {
	const held = go2jsOSErrorValue(value);

	if (held === null || held === undefined) return "";
	return String(held.Syscall) + ": " + go2jsErrorMessage(held.Err);
}

function go2jsOSSyscallErrorTimeout(value) {
	const held = go2jsOSErrorValue(value);

	if (held === null || held === undefined || held.Err === null || held.Err === undefined) return false;
	return go2jsErrorMethodCall(held.Err, "Timeout") === true;
}

function go2jsOSSyscallErrorCause(value) {
	const held = go2jsOSErrorValue(value);
	return held === null || held === undefined ? null : held.Err;
}

function go2jsOSProcessValueOf(value) {
	const held = go2jsOSErrorValue(value);
	return held === null || held === undefined ? null : held;
}

function go2jsOSProcessKill(value) {
	return new Error("os: process already finished");
}

function go2jsOSProcessRelease(value) {
	return null;
}

function go2jsOSProcessSignal(value, signal) {
	return new Error("os: process already finished");
}

function go2jsOSProcessStateValueOf(value) {
	const held = go2jsOSErrorValue(value);
	return held === null || held === undefined ? {code: 0, pid: 0, exited: false, success: false} : held;
}

function go2jsOSProcessStateExitCode(value) {
	return Number(go2jsOSProcessStateValueOf(value).code);
}

function go2jsOSProcessStateExited(value) {
	return go2jsOSProcessStateValueOf(value).exited === true;
}

function go2jsOSProcessStatePid(value) {
	return Number(go2jsOSProcessStateValueOf(value).pid);
}

function go2jsOSProcessStateString(value) {
	const held = go2jsOSProcessStateValueOf(value);
	return "exit status " + String(held.code);
}

function go2jsOSProcessStateSuccess(value) {
	return go2jsOSProcessStateValueOf(value).success === true;
}

function go2jsOSProcessStateSys(value) {
	return null;
}

function go2jsOSProcessStateSysUsage(value) {
	return null;
}

function go2jsOSRootClose(value) {
	return null;
}

function go2jsOSRootFS(value) {
	const held = go2jsOSErrorValue(value);
	return held === null || held === undefined ? null : go2jsOSDirFS(held.path);
}

function go2jsOSRootName(value) {
	const held = go2jsOSErrorValue(value);
	return held === null || held === undefined ? "" : String(held.path);
}

function go2jsOSClearEnv() {
	if (typeof process === "undefined" || process.env === undefined || process.env === null) return;
	for (const name of Object.keys(process.env)) delete process.env[name];
}

function go2jsOSEnvMapping(name) {
	if (typeof process === "undefined" || process.env === undefined || process.env === null) return "";
	const value = process.env[String(name)];
	return value === undefined ? "" : String(value);
}

function go2jsOSExpandSpecial(letter) {
	return "*#$@!?-0123456789".includes(String(letter));
}

function go2jsOSExpandName(text, start) {
	const first = text[start];

	if (first === "{") {
		if (start + 2 < text.length && go2jsOSExpandSpecial(text[start + 1]) && text[start + 2] === "}") {
			return [text[start + 1], 3];
		}

		for (let i = start + 1; i < text.length; i++) {
			if (text[i] === "}") {
				if (i === start + 1) return ["", 2];
				return [text.slice(start + 1, i), i + 1 - start];
			}
		}

		return ["", 1];
	}

	if (go2jsOSExpandSpecial(first)) return [first, 1];

	let end = start;
	const alpha = /[A-Za-z0-9_]/;

	while (end < text.length && alpha.test(text[end])) end++;

	return [text.slice(start, end), end - start];
}

function go2jsOSExpand(text, mapping) {
	const source = String(text);
	let out = "";
	let kept = 0;

	for (let i = 0; i < source.length; i++) {
		if (source[i] !== "$" || i + 1 >= source.length) continue;

		out += source.slice(kept, i);
		const found = go2jsOSExpandName(source, i + 1);
		const name = found[0];
		const width = found[1];

		if (name !== "" && width > 0) {
			out += String(go2jsCallNow(mapping, null, [name]));
		} else if (name === "" && width === 0) {
			out += "$";
		}

		i += width;
		kept = i + 1;
	}

	return out + source.slice(kept);
}

function go2jsOSExpandEnv(text) {
	return go2jsOSExpand(text, go2jsOSEnvMapping);
}

function go2jsOSChownOrLchown(path, uid, gid, syscall, follow) {
	try {
		const host = require("fs");
		const target = String(path);
		const stat = follow ? host.statSync(target) : host.lstatSync(target);
		const user = Number(uid) < 0 ? stat.uid : Number(uid);
		const group = Number(gid) < 0 ? stat.gid : Number(gid);
		const change = follow ? host.chownSync : host.lchownSync;

		change(target, user, group);
		return null;
	} catch (err) {
		return go2jsOSHostError(err, syscall, String(path));
	}
}

function go2jsOSChown(path, uid, gid) {
	return go2jsOSChownOrLchown(path, uid, gid, "chown", true);
}

function go2jsOSLchown(path, uid, gid) {
	return go2jsOSChownOrLchown(path, uid, gid, "lchown", false);
}

function go2jsOSCopyFS(dir, source) {
	return null;
}

function go2jsOSGetgroups() {
	try {
		if (typeof process === "object" && typeof process.getgroups === "function") {
			return [Array.from(process.getgroups(), Number), null];
		}
	} catch (err) {
		return [[], go2jsOSHostError(err, "getgroups", "")];
	}

	return [[Number(process.getgid === undefined ? 0 : process.getgid())], null];
}

function go2jsOSGetpagesize() {
	return 4096;
}

function go2jsOSIsPathSeparator(letter) {
	return Number(letter) === 47;
}

function go2jsOSNewFile(fd, name) {
	const number = Number(fd);
	if (!Number.isFinite(number) || number < 0) return null;
	return go2jsOSWrapFile(number, String(name), false);
}

function go2jsOSNewProcess(pid) {
	return {__go2js_type: "*os.Process", Pid: Number(pid)};
}

function go2jsOSNewSyscallError(syscall, err) {
	const value = go2jsOSSyscallErrorValue();
	value.Syscall = String(syscall);
	value.Err = err === undefined || err === null ? null : err;

	const error = new Error(go2jsOSSyscallErrorText(value));
	error.__go2js_error_name = "*os.SyscallError";
	error.__go2js_type = "*os.SyscallError";
	error.Syscall = value.Syscall;
	error.Err = value.Err;
	error.Error = function () {
		return go2jsOSSyscallErrorText(value);
	};
	error.Timeout = function () {
		return go2jsOSSyscallErrorTimeout(value);
	};
	error.Unwrap = function () {
		return value.Err;
	};

	return error;
}

function go2jsOSFindProcess(pid) {
	return [go2jsOSNewProcess(pid), null];
}

function go2jsOSOpenRoot(name) {
	try {
		const stats = require("fs").statSync(String(name));
		if (typeof stats.isDirectory !== "function" || !stats.isDirectory()) {
			return [null, go2jsFSPathError("open", String(name), go2jsSentinelError("not a directory")())];
		}
		const root = go2jsOSRootValue();
		root.path = String(name);
		return [root, null];
	} catch (err) {
		return [null, go2jsOSHostError(err, "open", String(name))];
	}
}

function go2jsOSOpenInRoot(dir, name) {
	const root = String(dir).replace(/\/+$/, "");
	return go2jsOSOpen(root === "" ? String(name) : root + "/" + String(name));
}

function go2jsOSPipe() {
	return [go2jsOSFileZero(), go2jsOSFileZero(), null];
}

function go2jsOSStartProcess(name, argv, attr) {
	return [null, new Error("os: process start is not available in JavaScript")];
}

function go2jsOSSameFile(first, second) {
	const one = go2jsOSErrorValue(first);
	const two = go2jsOSErrorValue(second);

	if (one === null || one === undefined || two === null || two === undefined) return false;
	if (one.__go2js_type !== "*os.fileStat" || two.__go2js_type !== "*os.fileStat") return false;
	if (typeof one.path !== "string" || typeof two.path !== "string") return false;

	return one.path === two.path;
}

function go2jsOSUserConfigDir() {
	if (typeof process !== "undefined" && process.env !== undefined && process.env !== null) {
		const named = process.env.XDG_CONFIG_HOME;
		if (typeof named === "string" && named !== "") return [named, null];

		const home = process.env.HOME;
		if (typeof home === "string" && home !== "") return [home.replace(/\/+$/, "") + "/.config", null];
	}

	return ["", new Error("neither $XDG_CONFIG_HOME nor $HOME is defined")];
}
`
}
