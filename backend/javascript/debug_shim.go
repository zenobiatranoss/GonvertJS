package javascript

// The debug package is reached by test helpers that report where a panic came
// from. A JavaScript stack names the functions the emitter wrote rather than the
// ones the program declared, and each frame is a line of the generated program
// rather than a place in the Go source. Both are read back through the table the
// emitter writes of the lines it wrote, so that a trace names the Go functions
// and the Go places a Go program would have named.
var debugFuncs = map[string]string{
	"Stack":      "go2jsDebugStack",
	"PrintStack": "go2jsDebugPrintStack",

	"SetGCPercent":    "go2jsDebugSetGCPercent",
	"SetPanicOnFault": "go2jsDebugSetPanicOnFault",
	"SetMaxStack":     "go2jsDebugSetMaxStack",
	"SetMaxThreads":   "go2jsDebugSetMaxThreads",
	"FreeOSMemory":    "go2jsDebugFreeOSMemory",
	"SetMemoryLimit":  "go2jsDebugSetMemoryLimit",

	"ParseBuildInfo": "go2jsDebugParseBuildInfo",
	"ReadBuildInfo":  "go2jsDebugReadBuildInfo",
	"ReadGCStats":    "go2jsDebugReadGCStats",
	"SetCrashOutput": "go2jsDebugSetCrashOutput",
	"SetTraceback":   "go2jsDebugSetTraceback",
	"WriteHeapDump":  "go2jsDebugWriteHeapDump",
}

func debugRuntimeSource() string {
	return `// go2jsDebugStack reports the stack a Go program would have printed for the
// place it is in, which is the goroutine it is on and the frames of the program
// that ran on it, one after another. The frame of debug.Stack itself is left
// out, since the trace of a program is what was asked for.
function go2jsDebugStack() {
	return "goroutine 1 [running]:\n" + go2jsFramesText(go2jsGoFrames());
}

// go2jsDebugPrintStack writes the same trace, which is what debug.PrintStack
// writes of what debug.Stack returns.
function go2jsDebugPrintStack() {
	go2jsPrint(go2jsDebugStack());
}

// The knobs below tune a collector and a stack this runtime does not have, so
// each hands back the setting a program that never touched it would have found.
function go2jsDebugSetGCPercent(percent) {
	return 100;
}

function go2jsDebugSetPanicOnFault(enabled) {
	return false;
}

function go2jsDebugSetMaxStack(bytes) {
	return 1000000000;
}

function go2jsDebugSetMaxThreads(threads) {
	return 10000;
}

function go2jsDebugSetMemoryLimit(limit) {
	return 9223372036854775807n;
}

function go2jsDebugFreeOSMemory() {
	return null;
}

function go2jsDebugModule(path, version, sum, replace) {
	return {
		__go2js_type: "debug.Module",
		Path: path === undefined || path === null ? "" : String(path),
		Version: version === undefined || version === null ? "" : String(version),
		Sum: sum === undefined || sum === null ? "" : String(sum),
		Replace: replace === undefined ? null : replace
	};
}

function go2jsDebugBuildSetting(key, value) {
	return {
		__go2js_type: "debug.BuildSetting",
		Key: key === undefined || key === null ? "" : String(key),
		Value: value === undefined || value === null ? "" : String(value)
	};
}

function go2jsDebugBuildInfo(goVersion, path, main, deps, settings) {
	return {
		__go2js_type: "debug.BuildInfo",
		GoVersion: goVersion === undefined || goVersion === null ? "" : String(goVersion),
		Path: path === undefined || path === null ? "" : String(path),
		Main: main === undefined || main === null ? go2jsDebugModule("", "", "", null) : main,
		Deps: deps === undefined || deps === null ? go2jsSliceTyped("[]*debug.Module", []) : deps,
		Settings: settings === undefined || settings === null ? go2jsSliceTyped("[]debug.BuildSetting", []) : settings,
		String: function() { return go2jsDebugBuildInfoString(this); }
	};
}

function go2jsDebugCrashOptions() {
	return {__go2js_type: "debug.CrashOptions"};
}

function go2jsDebugGCStats() {
	return {
		__go2js_type: "debug.GCStats",
		LastGC: go2jsTimeZero(),
		NumGC: 0,
		PauseTotal: go2jsDuration(0),
		Pause: go2jsSliceTyped("[]time.Duration", []),
		PauseEnd: go2jsSliceTyped("[]time.Time", []),
		PauseQuantiles: go2jsSliceTyped("[]time.Duration", [])
	};
}

function go2jsDebugDeref(value) {
	return value !== null && value !== undefined && typeof value[go2jsPointerGet] === "function" ? go2jsDeref(value) : value;
}

function go2jsDebugNeedsQuoting(value, equals) {
	const text = String(value);
	const backtick = String.fromCharCode(96);

	if (text.length === 0) return equals;
	return text.indexOf(" ") !== -1 || text.indexOf("\t") !== -1 || text.indexOf("\r") !== -1 ||
		text.indexOf("\n") !== -1 || text.indexOf('"') !== -1 || text.indexOf(backtick) !== -1 ||
		(equals && text.indexOf("=") !== -1);
}

function go2jsDebugBuildInfoString(info) {
	const bi = go2jsDebugDeref(info);
	let out = "";

	if (bi.GoVersion) out += "go\t" + bi.GoVersion + "\n";
	if (bi.Path) out += "path\t" + bi.Path + "\n";

	const formatModule = function(word, module) {
		if (module === null || module === undefined) return;
		let line = word + "\t" + module.Path + "\t" + module.Version;

		if (module.Replace === null || module.Replace === undefined) {
			line += "\t" + module.Sum + "\n";
		} else {
			out += line + "\n";
			formatModule("=>", module.Replace);
			out += "\n";
			return;
		}

		out += line;
	};

	if (bi.Main && (bi.Main.Path || bi.Main.Version || bi.Main.Sum || bi.Main.Replace)) formatModule("mod", bi.Main);
	for (const dep of bi.Deps || []) formatModule("dep", dep);
	for (const setting of bi.Settings || []) {
		const key = go2jsDebugNeedsQuoting(setting.Key, true) ? go2jsStrconvQuote(setting.Key) : setting.Key;
		const value = go2jsDebugNeedsQuoting(setting.Value, false) ? go2jsStrconvQuote(setting.Value) : setting.Value;
		out += "build\t" + key + "=" + value + "\n";
	}

	return out;
}

function go2jsDebugParseError(line, message) {
	return new Error("could not parse Go build info: line " + line + ": " + message);
}

function go2jsDebugParseModule(fields, line) {
	if (fields.length !== 2 && fields.length !== 3) {
		return [null, go2jsDebugParseError(line, "expected 2 or 3 columns; got " + fields.length)];
	}

	return [go2jsDebugModule(fields[0], fields[1], fields.length === 3 ? fields[2] : "", null), null];
}

function go2jsDebugParseBuildLine(text, line) {
	if (text.length === 0) return [null, go2jsDebugParseError(line, "build line missing '='")];

	const quote = text[0];
	let key;
	let rawValue;

	if (quote === '"' || quote === String.fromCharCode(96)) {
		const prefix = go2jsStrconvQuotedPrefix(text);
		if (prefix[1] !== null) return [null, go2jsDebugParseError(line, "invalid quoted key in build line")];
		if (prefix[0].length === text.length) return [null, go2jsDebugParseError(line, "build line missing '=' after quoted key")];
		if (text[prefix[0].length] !== "=") return [null, go2jsDebugParseError(line, "unexpected character after quoted key")];

		const unquoted = go2jsStrconvUnquote(prefix[0]);
		if (unquoted[1] !== null) return [null, go2jsDebugParseError(line, "invalid quoted key in build line")];
		key = unquoted[0];
		rawValue = text.slice(prefix[0].length + 1);
	} else {
		const equal = text.indexOf("=");
		if (equal < 1) return [null, go2jsDebugParseError(line, "build line with missing key")];
		key = text.slice(0, equal);
		rawValue = text.slice(equal + 1);
	}

	let value = rawValue;
	if (rawValue.length > 0 && (rawValue[0] === '"' || rawValue[0] === String.fromCharCode(96))) {
		const unquoted = go2jsStrconvUnquote(rawValue);
		if (unquoted[1] !== null) return [null, go2jsDebugParseError(line, "invalid quoted value in build line")];
		value = unquoted[0];
	}

	return [go2jsDebugBuildSetting(key, value), null];
}

function go2jsDebugParseBuildInfo(data) {
	const info = go2jsDebugBuildInfo("", "", go2jsDebugModule("", "", "", null), go2jsSliceTyped("[]*debug.Module", []), go2jsSliceTyped("[]debug.BuildSetting", []));
	const lines = String(data === null || data === undefined ? "" : data).split("\n");
	let last = null;

	for (let index = 0; index < lines.length; index++) {
		const line = lines[index];
		const number = index + 1;

		if (line.startsWith("path\t")) {
			info.Path = line.slice(5);
			continue;
		}

		if (line.startsWith("mod\t")) {
			const parsed = go2jsDebugParseModule(line.slice(4).split("\t"), number);
			if (parsed[1] !== null) return [null, parsed[1]];
			info.Main = parsed[0];
			last = parsed[0];
			continue;
		}

		if (line.startsWith("dep\t")) {
			const parsed = go2jsDebugParseModule(line.slice(4).split("\t"), number);
			if (parsed[1] !== null) return [null, parsed[1]];
			info.Deps.push(parsed[0]);
			last = parsed[0];
			continue;
		}

		if (line.startsWith("=>\t")) {
			const fields = line.slice(3).split("\t");
			if (fields.length !== 3) return [null, go2jsDebugParseError(number, "expected 3 columns for replacement; got " + fields.length)];
			if (last === null) return [null, go2jsDebugParseError(number, "replacement with no module on previous line")];
			last.Replace = go2jsDebugModule(fields[0], fields[1], fields[2], null);
			last = null;
			continue;
		}

		if (line.startsWith("build\t")) {
			const parsed = go2jsDebugParseBuildLine(line.slice(6), number);
			if (parsed[1] !== null) return [null, parsed[1]];
			info.Settings.push(parsed[0]);
		}
	}

	return [info, null];
}

function go2jsDebugReadBuildInfo() {
	return [go2jsDebugBuildInfo("", "command-line-arguments", go2jsDebugModule("", "", "", null), go2jsSliceTyped("[]*debug.Module", []), go2jsSliceTyped("[]debug.BuildSetting", [])), true];
}

function go2jsDebugReadGCStats(stats) {
	const target = go2jsDebugDeref(stats);
	if (target === null || target === undefined) return;

	target.LastGC = go2jsTimeZero();
	target.NumGC = 0;
	target.PauseTotal = go2jsDuration(0);
	target.Pause = go2jsSliceTyped("[]time.Duration", []);
	target.PauseEnd = go2jsSliceTyped("[]time.Time", []);
	target.PauseQuantiles = go2jsSliceTyped("[]time.Duration", []);
}

function go2jsDebugSetCrashOutput(file, options) {
	return null;
}

function go2jsDebugSetTraceback(level) {
	return null;
}

function go2jsDebugWriteHeapDump(fd) {
	return null;
}`
}

func init() {
	stdlibFuncMaps["debug"] = debugFuncs
	supportedStdlibPackages["debug"] = funcSet(debugFuncs)

	packageTypes["debug.BuildInfo"] = "go2jsDebugBuildInfo"
	packageTypes["debug.BuildSetting"] = "go2jsDebugBuildSetting"
	packageTypes["debug.CrashOptions"] = "go2jsDebugCrashOptions"
	packageTypes["debug.GCStats"] = "go2jsDebugGCStats"
	packageTypes["debug.Module"] = "go2jsDebugModule"
}
