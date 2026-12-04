package javascript

// fsFuncs are the package functions of io/fs. The short and full package names
// reach the same helpers, so either spelling of an import compiles to one
// runtime implementation.
var fsFuncs = map[string]string{
	"FileInfoToDirEntry": "go2jsFSFileInfoToDirEntry",
	"FormatDirEntry":     "go2jsFSFormatDirEntry",
	"FormatFileInfo":     "go2jsFSFormatFileInfo",
	"Glob":               "go2jsFSGlob",
	"ReadDir":            "go2jsFSReadDir",
	"ReadFile":           "go2jsFSReadFile",
	"Stat":               "go2jsFSStat",
	"Sub":                "go2jsFSSub",
	"ValidPath":          "go2jsFSValidPath",
	"WalkDir":            "go2jsFSWalkDir",
}

func init() {
	stdlibFuncMaps["fs"] = fsFuncs
	stdlibFuncMaps["io/fs"] = fsFuncs

	for _, key := range []string{"fs.PathError", "io/fs.PathError"} {
		packageTypes[key] = "go2jsFSPathErrorZero"
	}

	for _, key := range []string{
		"io/fs.DirEntry",
		"io/fs.FS",
		"io/fs.File",
		"io/fs.FileInfo",
		"io/fs.FileMode",
		"io/fs.GlobFS",
		"io/fs.ReadDirFS",
		"io/fs.ReadDirFile",
		"io/fs.ReadFileFS",
		"io/fs.StatFS",
		"io/fs.SubFS",
		"io/fs.WalkDirFunc",
	} {
		reportOnlyTypes[key] = ""
	}

	for key, value := range map[string]string{
		"fs.PathError.Error":      "go2jsFSPathErrorErrorMethod",
		"fs.PathError.Unwrap":     "go2jsFSPathErrorUnwrapMethod",
		"fs.PathError.Timeout":    "go2jsFSPathErrorTimeoutMethod",
		"io/fs.PathError.Error":   "go2jsFSPathErrorErrorMethod",
		"io/fs.PathError.Unwrap":  "go2jsFSPathErrorUnwrapMethod",
		"io/fs.PathError.Timeout": "go2jsFSPathErrorTimeoutMethod",
	} {
		shimValueMethods[key] = value
	}

	sentinels := map[string]string{
		"ErrInvalid":    `go2jsSentinelError("invalid argument")`,
		"ErrPermission": `go2jsSentinelError("permission denied")`,
		"ErrExist":      `go2jsSentinelError("file already exists")`,
		"ErrNotExist":   `go2jsSentinelError("file does not exist")`,
		"ErrClosed":     `go2jsSentinelError("file already closed")`,
	}

	for _, path := range []string{"fs", "io/fs"} {
		for name, value := range sentinels {
			key := path + "." + name
			packageVarValues[key] = value
			packageVarTypes[key] = "error"
		}
	}
}

func ioFSRuntimeSource() string {
	return /* js */ `
// go2jsFSPathError is the error a filesystem hands back when an operation could
// not be carried out. It keeps the operation and the name apart from the
// condition, so the message and the unwrapped error agree with Go.
function go2jsFSPathErrorZero() {
	const problem = new Error("");

	problem.__go2js_type = "*fs.PathError";
	problem.Op = "";
	problem.Path = "";
	problem.Err = null;
	problem.Error = function () {
		return go2jsFSPathErrorMessage(this);
	};
	problem.Unwrap = function () {
		return go2jsFSPathErrorCause(this);
	};
	problem.Timeout = function () {
		const cause = go2jsFSPathErrorCause(this);

		return go2jsErrorMethodCall(cause, "Timeout") === true;
	};

	return problem;
}

function go2jsFSPathErrorCause(problem) {
	if (problem === null || problem === undefined) {
		return null;
	}

	if (problem.Err !== undefined && problem.Err !== null) {
		return problem.Err;
	}

	return problem.err === undefined ? null : problem.err;
}

function go2jsFSPathErrorMessage(problem) {
	const cause = go2jsFSPathErrorCause(problem);
	const op = problem.Op === undefined || problem.Op === null ? String(problem.op === undefined ? "" : problem.op) : String(problem.Op);
	const path = problem.Path === undefined || problem.Path === null ? String(problem.path === undefined ? "" : problem.path) : String(problem.Path);

	return op + " " + path + ": " + go2jsErrorMessage(cause);
}

function go2jsFSPathError(op, path, err) {
	const problem = go2jsFSPathErrorZero();

	problem.Op = String(op === undefined || op === null ? "" : op);
	problem.Path = String(path === undefined || path === null ? "" : path);
	problem.Err = err === undefined ? null : err;
	problem.message = go2jsFSPathErrorMessage(problem);
	problem.cause = problem.Err;

	return problem;
}

function go2jsFSPathErrorErrorMethod(problem) {
	return go2jsFSPathErrorMessage(problem);
}

function go2jsFSPathErrorUnwrapMethod(problem) {
	return go2jsFSPathErrorCause(problem);
}

function go2jsFSPathErrorTimeoutMethod(problem) {
	return go2jsErrorMethodCall(go2jsFSPathErrorCause(problem), "Timeout") === true;
}

function go2jsFSInvalidPathError(op, name) {
	return go2jsFSPathError(op, name, go2jsSentinelError("invalid argument")());
}

function go2jsFSRewritePathError(err, name, op) {
	if (err === null || err === undefined || typeof err !== "object") {
		return err;
	}

	const named = err.Op === undefined || err.Op === null ? String(err.op === undefined ? op : err.op) : String(err.Op);
	const cause = err.Err === undefined || err.Err === null ? err.cause : err.Err;

	return go2jsFSPathError(named, name, cause === undefined || cause === null ? err : cause);
}

function go2jsFSUnwrap(value) {
	while (value !== null && value !== undefined && value.__go2js_interface === true) {
		value = value.value;
	}

	return value;
}

function go2jsFSHasMethod(value, method) {
	const target = go2jsFSUnwrap(value);

	return target !== null && target !== undefined && typeof go2jsLookupMember(target, method) === "function";
}

function* go2jsFSCall(value, method, ...args) {
	return yield* go2jsCallMethodGen(value, method, ...args);
}

// go2jsFSTimeString writes a moment the way the layout used for FileInfo
// formatting asks for it, including the location the moment was made in.
function go2jsFSTimeString(when) {
	const moment = go2jsFSUnwrap(when);
	const date = moment !== null && moment !== undefined && moment.value instanceof Date ? moment.value : new Date(moment);

	return go2jsTimeFormat(date, "2006-01-02 15:04:05", moment);
}

function go2jsFileModeStringOf(mode) {
	return go2jsFileModeStringMethod(mode);
}

function go2jsFSValidPath(name) {
	const text = go2jsStringify(name);

	if (!go2jsUTF8ValidString(text)) {
		return false;
	}

	if (text === ".") {
		return true;
	}

	let start = 0;

	for (;;) {
		let end = start;

		while (end < text.length && text[end] !== "/") {
			end++;
		}

		const element = text.slice(start, end);

		if (element === "" || element === "." || element === "..") {
			return false;
		}

		if (end === text.length) {
			return true;
		}

		start = end + 1;
	}
}

function go2jsFSSizeString(size) {
	const value = Number(size);

	if (value < 0) {
		return "-" + String(Math.trunc(-value));
	}

	return String(Math.trunc(value));
}

function* go2jsFSFormatFileInfo(info) {
	const name = yield* go2jsFSCall(info, "Name");
	const mode = yield* go2jsFSCall(info, "Mode");
	const size = yield* go2jsFSCall(info, "Size");
	const when = yield* go2jsFSCall(info, "ModTime");
	const directory = yield* go2jsFSCall(info, "IsDir");

	return go2jsFileModeStringOf(mode) + " " + go2jsFSSizeString(size) + " " + go2jsFSTimeString(when) + " " + String(name) + (directory === true ? "/" : "");
}

function* go2jsFSFormatDirEntry(dir) {
	const name = yield* go2jsFSCall(dir, "Name");
	const mode = yield* go2jsFSCall(dir, "Type");
	const directory = yield* go2jsFSCall(dir, "IsDir");
	const text = go2jsFileModeStringOf(go2jsFileModeTypeMethod(mode)).slice(0, -9);

	return text + " " + String(name) + (directory === true ? "/" : "");
}

function go2jsFSFileInfoToDirEntry(info) {
	if (info === null || info === undefined) {
		return null;
	}

	const entry = {
		__go2js_type: "fs.dirInfo",
		Name: function* () {
			return yield* go2jsFSCall(info, "Name");
		},
		IsDir: function* () {
			return yield* go2jsFSCall(info, "IsDir");
		},
		Type: function* () {
			const mode = yield* go2jsFSCall(info, "Mode");

			return go2jsFileModeTypeMethod(mode);
		},
		Info: function* () {
			return [info, null];
		},
		String: function* () {
			return yield* go2jsFSFormatDirEntry(entry);
		}
	};

	return entry;
}

function* go2jsFSClose(file) {
	if (file === null || file === undefined) {
		return;
	}

	try {
		yield* go2jsFSCall(file, "Close");
	} catch (error) {
		return;
	}
}

function* go2jsFSReadFile(fsys, name) {
	if (go2jsFSHasMethod(fsys, "ReadFile")) {
		return yield* go2jsFSCall(fsys, "ReadFile", name);
	}

	const opened = yield* go2jsFSCall(fsys, "Open", name);
	const file = opened[0];
	const err = opened[1];

	if (err !== null && err !== undefined) {
		return [null, err];
	}

	const result = yield* go2jsIOReadAll(file);

	yield* go2jsFSClose(file);

	return result;
}

function* go2jsFSStat(fsys, name) {
	if (go2jsFSHasMethod(fsys, "Stat")) {
		return yield* go2jsFSCall(fsys, "Stat", name);
	}

	const opened = yield* go2jsFSCall(fsys, "Open", name);
	const file = opened[0];
	const err = opened[1];

	if (err !== null && err !== undefined) {
		return [null, err];
	}

	const info = yield* go2jsFSCall(file, "Stat");

	yield* go2jsFSClose(file);

	return info;
}

function* go2jsFSReadDir(fsys, name) {
	if (go2jsFSHasMethod(fsys, "ReadDir")) {
		return yield* go2jsFSCall(fsys, "ReadDir", name);
	}

	const opened = yield* go2jsFSCall(fsys, "Open", name);
	const file = opened[0];
	const err = opened[1];

	if (err !== null && err !== undefined) {
		return [null, err];
	}

	if (!go2jsSatisfiesInterface(go2jsFSUnwrap(file), "fs.ReadDirFile")) {
		yield* go2jsFSClose(file);

		return [null, go2jsFSPathError("readdir", name, go2jsSentinelError("not implemented")())];
	}

	const listed = yield* go2jsFSCall(file, "ReadDir", -1);

	yield* go2jsFSClose(file);

	if (listed[1] !== null && listed[1] !== undefined) {
		return listed;
	}

	const entries = go2jsSliceArgs(listed[0]);

	entries.sort((one, other) => {
		const left = go2jsStringify(one.Name());
		const right = go2jsStringify(other.Name());

		return left < right ? -1 : left > right ? 1 : 0;
	});

	return [entries, null];
}

function go2jsFSHasMeta(pattern) {
	const text = go2jsStringify(pattern);

	for (let i = 0; i < text.length; i++) {
		if ("*?[\\".indexOf(text[i]) !== -1) {
			return true;
		}
	}

	return false;
}

function go2jsFSCleanGlobPath(path) {
	const text = go2jsStringify(path);

	if (text === "") {
		return ".";
	}

	return text.slice(0, text.length - 1);
}

function* go2jsFSGlobDir(fsys, dir, pattern, matches, depth) {
	const listed = yield* go2jsFSReadDir(fsys, dir);
	const entries = listed[0];

	if (listed[1] !== null && listed[1] !== undefined) {
		return [matches, null];
	}

	for (const entry of entries) {
		const name = yield* go2jsFSCall(entry, "Name");
		const matched = go2jsPathMatch(pattern, name);

		if (matched[1] !== null && matched[1] !== undefined) {
			return [matches, matched[1]];
		}

		if (matched[0] === true) {
			matches.push(go2jsPathJoin(dir, name));
		}
	}

	return [matches, null];
}

function* go2jsFSGlobAt(fsys, pattern, depth) {
	if (depth > 10000) {
		return [null, go2jsPathBadPattern()];
	}

	if (go2jsFSHasMethod(fsys, "Glob")) {
		return yield* go2jsFSCall(fsys, "Glob", pattern);
	}

	const checked = go2jsPathMatch(pattern, "");

	if (checked[1] !== null && checked[1] !== undefined) {
		return [null, checked[1]];
	}

	if (!go2jsFSHasMeta(pattern)) {
		const info = yield* go2jsFSStat(fsys, pattern);

		if (info[1] !== null && info[1] !== undefined) {
			return [null, null];
		}

		return [[pattern], null];
	}

	const split = go2jsPathSplit(pattern);
	const dir = go2jsFSCleanGlobPath(split[0]);
	const file = split[1];

	if (!go2jsFSHasMeta(dir)) {
		return yield* go2jsFSGlobDir(fsys, dir, file, [], depth);
	}

	if (dir === pattern) {
		return [null, go2jsPathBadPattern()];
	}

	const roots = yield* go2jsFSGlobAt(fsys, dir, depth + 1);

	if (roots[1] !== null && roots[1] !== undefined) {
		return roots;
	}

	let matches = [];

	for (const root of roots[0]) {
		const found = yield* go2jsFSGlobDir(fsys, root, file, matches, depth);

		if (found[1] !== null && found[1] !== undefined) {
			return [null, found[1]];
		}

		matches = found[0];
	}

	return [matches, null];
}

function* go2jsFSGlob(fsys, pattern) {
	return yield* go2jsFSGlobAt(fsys, pattern, 0);
}

function go2jsFSSubShorten(name, dir) {
	const text = go2jsStringify(name);

	if (text === dir) {
		return ".";
	}

	if (text.length >= dir.length + 2 && text[dir.length] === "/" && text.slice(0, dir.length) === dir) {
		return text.slice(dir.length + 1);
	}

	return null;
}

function go2jsFSSubFixErr(err, dir) {
	if (err === null || err === undefined || typeof err !== "object") {
		return err;
	}

	const path = err.Path === undefined || err.Path === null ? err.path : err.Path;
	const short = typeof path === "string" ? go2jsFSSubShorten(path, dir) : null;

	if (short !== null) {
		err.Path = short;
		err.path = short;
		err.message = go2jsFSPathErrorMessage(err);
	}

	return err;
}

function go2jsFSSubFS(fsys, dir) {
	const sub = {
		__go2js_type: "*fs.subFS",
		fsys: fsys,
		dir: dir,
		Open: function* (name) {
			const full = yield* go2jsFSSubFullName(sub, "open", name);

			if (full[1] !== null && full[1] !== undefined) {
				return [null, full[1]];
			}

			const opened = yield* go2jsFSCall(fsys, "Open", full[0]);

			return [opened[0], go2jsFSSubFixErr(opened[1], dir)];
		},
		ReadDir: function* (name) {
			const full = yield* go2jsFSSubFullName(sub, "read", name);

			if (full[1] !== null && full[1] !== undefined) {
				return [null, full[1]];
			}

			const listed = yield* go2jsFSReadDir(fsys, full[0]);

			return [listed[0], go2jsFSSubFixErr(listed[1], dir)];
		},
		ReadFile: function* (name) {
			const full = yield* go2jsFSSubFullName(sub, "readfile", name);

			if (full[1] !== null && full[1] !== undefined) {
				return [null, full[1]];
			}

			const content = yield* go2jsFSReadFile(fsys, full[0]);

			return [content[0], go2jsFSSubFixErr(content[1], dir)];
		},
		Glob: function* (pattern) {
			const checked = go2jsPathMatch(pattern, "");

			if (checked[1] !== null && checked[1] !== undefined) {
				return [null, checked[1]];
			}

			if (pattern === ".") {
				return [["."], null];
			}

			const found = yield* go2jsFSGlob(fsys, dir + "/" + String(pattern));
			const names = [];

			for (const name of found[0]) {
				const short = go2jsFSSubShorten(name, dir);

				if (short === null) {
					return [null, go2jsSentinelError("invalid result from inner fsys Glob: " + String(name) + " not in " + dir)()];
				}

				names.push(short);
			}

			return [names, go2jsFSSubFixErr(found[1], dir)];
		},
		Sub: function* (name) {
			if (name === ".") {
				return [sub, null];
			}

			const full = yield* go2jsFSSubFullName(sub, "sub", name);

			if (full[1] !== null && full[1] !== undefined) {
				return [null, full[1]];
			}

			return [go2jsFSSubFS(fsys, full[0]), null];
		}
	};

	return sub;
}

function* go2jsFSSubFullName(sub, op, name) {
	if (!go2jsFSValidPath(name)) {
		return ["", go2jsFSInvalidPathError(op, name)];
	}

	return [go2jsPathJoin(sub.dir, name), null];
}

function* go2jsFSSub(fsys, dir) {
	const text = go2jsStringify(dir);

	if (!go2jsFSValidPath(text)) {
		return [null, go2jsFSPathError("sub", text, go2jsSentinelError("invalid argument")())];
	}

	if (text === ".") {
		return [fsys, null];
	}

	if (go2jsFSHasMethod(fsys, "Sub")) {
		return yield* go2jsFSCall(fsys, "Sub", text);
	}

	return [go2jsFSSubFS(fsys, text), null];
}

function* go2jsFSWalkVisit(fn, name, entry, err) {
	return yield* go2jsCall(fn, null, [name, entry, err]);
}

function* go2jsFSWalkAt(fsys, name, entry, fn, depth) {
	const answer = yield* go2jsFSWalkVisit(fn, name, entry, null);
	let directory = false;

	if (entry !== null && entry !== undefined) {
		directory = (yield* go2jsFSCall(entry, "IsDir")) === true;
	}

	if (answer !== null && answer !== undefined || !directory) {
		if (answer === go2jsFilepathSkipDir && directory) {
			return null;
		}

		return answer === undefined ? null : answer;
	}

	const listed = yield* go2jsFSReadDir(fsys, name);
	let err = listed[1];

	if (err !== null && err !== undefined) {
		const reported = yield* go2jsFSWalkVisit(fn, name, entry, err);

		if (reported !== null && reported !== undefined) {
			if (reported === go2jsFilepathSkipDir && directory) {
				return null;
			}

			return reported;
		}
	}

	for (const child of listed[0]) {
		const childName = yield* go2jsFSCall(child, "Name");
		const problem = yield* go2jsFSWalkAt(fsys, go2jsPathJoin(name, childName), child, fn, depth + 1);

		if (problem === go2jsFilepathSkipDir) {
			break;
		}

		if (problem !== null && problem !== undefined) {
			return problem;
		}
	}

	return null;
}

function* go2jsFSWalkDir(fsys, root, fn) {
	const info = yield* go2jsFSStat(fsys, root);
	let answer;

	if (info[1] !== null && info[1] !== undefined) {
		answer = yield* go2jsFSWalkVisit(fn, root, null, info[1]);
	} else {
		answer = yield* go2jsFSWalkAt(fsys, root, go2jsFSFileInfoToDirEntry(info[0]), fn, 0);
	}

	if (answer === go2jsFilepathSkipDir || answer === go2jsFilepathSkipAll) {
		return null;
	}

	return answer === undefined ? null : answer;
}

function go2jsOSDirFSPath(root, name, op) {
	if (!go2jsFSValidPath(name)) {
		return [null, go2jsFSInvalidPathError(op, name)];
	}

	if (root === "") {
		return [null, go2jsFSPathError(op, name, go2jsSentinelError("os: DirFS with empty root")())];
	}

	return [go2jsPathJoin(root, name), null];
}

function go2jsOSDirFS(dir) {
	const root = go2jsStringify(dir);
	const result = {
		__go2js_type: "os.dirFS",
		dir: root,
		Open: function (name) {
			const joined = go2jsOSDirFSPath(root, name, "open");

			if (joined[1] !== null) {
				return [null, joined[1]];
			}

			const opened = go2jsOSOpen(joined[0]);

			return [opened[0], go2jsFSRewritePathError(opened[1], name, "open")];
		},
		ReadFile: function (name) {
			const joined = go2jsOSDirFSPath(root, name, "readfile");

			if (joined[1] !== null) {
				return [null, joined[1]];
			}

			const content = go2jsOSReadFile(joined[0]);

			return [content[0], go2jsFSRewritePathError(content[1], name, "open")];
		},
		ReadDir: function (name) {
			const joined = go2jsOSDirFSPath(root, name, "readdir");

			if (joined[1] !== null) {
				return [null, joined[1]];
			}

			const listed = go2jsOSReadDir(joined[0]);

			return [listed[0], go2jsFSRewritePathError(listed[1], name, "open")];
		},
		Stat: function (name) {
			const joined = go2jsOSDirFSPath(root, name, "stat");

			if (joined[1] !== null) {
				return [null, joined[1]];
			}

			try {
				return [go2jsOSFileInfo(name, require("fs").statSync(joined[0])), null];
			} catch (err) {
				return [null, go2jsFSRewritePathError(go2jsOSHostError(err, "stat", joined[0]), name, "stat")];
			}
		}
	};

	return result;
}

go2jsRegisterInterface("fs.FS", ["Open"]);
go2jsRegisterInterface("fs.GlobFS", ["Open", "Glob"]);
go2jsRegisterInterface("fs.ReadDirFS", ["Open", "ReadDir"]);
go2jsRegisterInterface("fs.ReadDirFile", ["ReadDir"]);
go2jsRegisterInterface("fs.ReadFileFS", ["Open", "ReadFile"]);
go2jsRegisterInterface("fs.StatFS", ["Open", "Stat"]);
go2jsRegisterInterface("fs.SubFS", ["Open", "Sub"]);
go2jsRegisterInterface("fs.DirEntry", ["Name", "IsDir", "Type", "Info"]);
go2jsRegisterInterface("fs.FileInfo", ["Name", "Size", "Mode", "ModTime", "IsDir", "Sys"]);
go2jsRegisterInterface("fs.File", ["Stat", "Read", "Close"]);
`
}
