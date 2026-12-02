package javascript

var runtimeFuncs = map[string]string{
	"Callers":       "go2jsRuntimeCallers",
	"CallersFrames": "go2jsRuntimeCallersFrames",
	"Caller":        "go2jsRuntimeCaller",
	"FuncForPC":     "go2jsRuntimeFuncForPC",
	"NumCPU":        "go2jsRuntimeNumCPU",
	"GOMAXPROCS":    "go2jsRuntimeNumCPU",
	"NumGoroutine":  "go2jsRuntimeNumGoroutine",
	"GC":            "go2jsRuntimeGC",
	"KeepAlive":     "go2jsRuntimeKeepAlive",
	"Goexit":        "go2jsRuntimeGoexit",
	"Version":       "go2jsRuntimeVersion",
	"Gosched":       "go2jsRuntimeGosched",
	"ReadMemStats":  "go2jsRuntimeReadMemStats",
	"SetFinalizer":  "go2jsRuntimeSetFinalizer",
	"GOROOT":        "go2jsRuntimeGOROOT",
	"NumCgoCall":    "go2jsRuntimeNumCPU",

	// A program has one thread of its own here and no profiler to feed, so these
	// settle for what a program that never asked for them would see.
	"LockOSThread":            "go2jsRuntimeNothing",
	"UnlockOSThread":          "go2jsRuntimeNothing",
	"Breakpoint":              "go2jsRuntimeNothing",
	"Stack":                   "go2jsRuntimeStack",
	"SetBlockProfileRate":     "go2jsRuntimeNothing",
	"SetCPUProfileRate":       "go2jsRuntimeNothing",
	"SetMutexProfileFraction": "go2jsRuntimeZero",

	"AddCleanup":          "go2jsRuntimeAddCleanup",
	"BlockProfile":        "go2jsRuntimeProfile",
	"CPUProfile":          "go2jsRuntimeCPUProfile",
	"GoroutineProfile":    "go2jsRuntimeProfile",
	"MemProfile":          "go2jsRuntimeProfile",
	"MutexProfile":        "go2jsRuntimeProfile",
	"ReadTrace":           "go2jsRuntimeReadTrace",
	"SetCgoTraceback":     "go2jsRuntimeNothing",
	"StartTrace":          "go2jsRuntimeNothing",
	"StopTrace":           "go2jsRuntimeNothing",
	"ThreadCreateProfile": "go2jsRuntimeProfile",
}

var runtimeConstants = map[string]string{
	"GOOS":           `"linux"`,
	"GOARCH":         `"amd64"`,
	"Compiler":       `"gc"`,
	"MemProfileRate": `go2jsRuntimeMemProfileRate`,
}

var runtimePlainTypes = []string{
	"Frame",
	"Frames",
	"Func",
	"BlockProfileRecord",
	"Cleanup",
	"Error",
	"MemProfileRecord",
	"MemStats",
	"PanicNilError",
	"Pinner",
	"StackRecord",
	"TypeAssertionError",
}

func runtimeShimRuntimeSource() string {
	// A JavaScript stack holds the places themselves rather than the program
	// counters of a Go program, so a program counter is the place a frame stands
	// in the frames of the last runtime.Callers. The shapes still have to line up
	// with the Go signatures: Callers answers with a slice and Caller with the
	// four values a comma-ok call reads.
	return `// go2jsCallerFrames are the frames the last call to runtime.Callers stood on.
// A JavaScript stack holds the places themselves rather than the program
// counters a Go stack holds, so what is held here is the frames and a program
// counter is the place in them it stands for.
let go2jsCallerFrames = [];

function go2jsRuntimeCallers(skip, programCounters) {
	// Callers counts the frame of Callers itself at zero, so the frame of the
	// caller is one past the skip, while Caller counts the frame of its caller
	// at zero.
	const frames = go2jsProgramFrames(skip - 1);

	go2jsCallerFrames = frames;

	if (programCounters === null || programCounters === undefined) {
		return 0;
	}

	const count = Math.min(frames.length, go2jsSliceLen(programCounters));

	// A program counter of zero names no function, so the counters start at
	// one. That keeps the first frame off the value runtime.FuncForPC refuses.
	for (let i = 0; i < count; i++) {
		programCounters[i] = i + 1;
	}

	return count;
}

function go2jsRuntimeCallersFrames(programCounters) {
	let at = 0;

	return {
		type: "*runtime.Frames",
		Next() {
			// A span of program counters that is used up answers with the zero
			// frame rather than with nothing, which is what a caller reads the
			// end of the frames off.
			if (programCounters === null || programCounters === undefined || at >= go2jsSliceLen(programCounters)) {
				return [go2jsRuntimeZeroFrame(), false];
			}

			const frame = programCounters[at] > 0 ? go2jsCallerFrames[programCounters[at] - 1] : undefined;
			const pc = programCounters[at];

			at++;

			if (frame === undefined) {
				return [go2jsRuntimeZeroFrame(), false];
			}

			return [go2jsRuntimeFrame(frame, pc), true];
		}
	};
}

function go2jsRuntimeCaller(skip) {
	const frames = go2jsProgramFrames(skip);
	const frame = frames[0];

	if (frame === undefined) {
		return [0, "", 0, false];
	}

	// The counter names the frame this call stands on rather than nothing, so
	// that a caller handing it to runtime.FuncForPC reads a name back. The
	// counters are one based, which leaves zero naming no function at all.
	go2jsCallerFrames = frames;

	return [1, frame.file, frame.line, true];
}

// go2jsProgramFrames is the frames of the program the caller of runtime.Caller
// stands on, with the frame of the caller itself at zero. The runtime's own
// frames are left out, so a step of one names the caller of the caller, which
// is what Caller asks for.
function go2jsProgramFrames(skip) {
	const frames = go2jsGoFrames();
	const from = typeof skip === "number" && skip > 0 ? Math.trunc(skip) : 0;
	const current = frames.slice(from);

	// A deferred call stands on the frames of the panic it runs under, which
	// are no longer on the JavaScript stack, so they follow the frames it does
	// stand on while its defers run.
	if (go2jsDeferPanicActive && go2jsRecoverHook !== null && go2jsRecoverPanicFrames !== null) {
		return current.concat(go2jsRecoverPanicFrames);
	}

	return current;
}

// go2jsRuntimeFrame is one frame written the way runtime.Frame writes it, with
// the function reachable both as a value and by its name.
function go2jsRuntimeFrame(frame, pc) {
	return {
		type: "runtime.Frame",
		PC: pc,
		Func: go2jsRuntimeFunc(frame.name),
		Function: frame.name,
		File: frame.file,
		Line: frame.line,
		Entry: 0
	};
}

// go2jsRuntimeZeroFrame is the frame a span of program counters ends on, which
// names nothing and stands nowhere.
function go2jsRuntimeZeroFrame() {
	return {
		type: "runtime.Frame",
		PC: 0,
		Func: null,
		Function: "",
		File: "",
		Line: 0,
		Entry: 0
	};
}

// go2jsRuntimeFunc is a function a frame names, which reports the name it was
// declared under.
function go2jsRuntimeFunc(name) {
	return {
		type: "*runtime.Func",
		name: name,
		Name() {
			return this.name;
		}
	};
}

function go2jsRuntimeNumCPU() {
	return 1;
}

function go2jsRuntimeNumGoroutine() {
	return Math.max(1, go2jsLiveTasks);
}

// go2jsRuntimeReadMemStats fills in what the engine can say about its memory, as
// the fields Go's statistics are named, and leaves the counts it has no way to
// know at zero.
class MemStats {
	constructor() {
		this.Alloc = 0; this.TotalAlloc = 0; this.Sys = 0; this.Lookups = 0; this.Mallocs = 0; this.Frees = 0;
		this.HeapAlloc = 0; this.HeapSys = 0; this.HeapIdle = 0; this.HeapInuse = 0; this.HeapReleased = 0; this.HeapObjects = 0;
		this.StackInuse = 0; this.StackSys = 0; this.NextGC = 0; this.LastGC = 0; this.PauseTotalNs = 0; this.NumGC = 0; this.NumForcedGC = 0;
	}
}

function go2jsRuntimeReadMemStats(stats) {
	const target = go2jsUnwrap(stats);
	const usage = process.memoryUsage();

	if (target === null || target === undefined || typeof target !== "object") {
		return null;
	}

	target.Alloc = usage.heapUsed;
	target.TotalAlloc = usage.heapUsed;
	target.Sys = usage.rss;
	target.HeapAlloc = usage.heapUsed;
	target.HeapSys = usage.heapTotal;
	target.HeapInuse = usage.heapUsed;

	return null;
}

function go2jsRuntimeSetFinalizer(value, finalizer) {
	return null;
}

function go2jsRuntimeGOROOT() {
	return "/usr/local/go";
}

// go2jsRuntimeStack fills buf with as much of the trace as fits, and says how
// many bytes it wrote.
function go2jsRuntimeStack(buf, all) {
	const bytes = go2jsStringToBytes(go2jsDebugStack());
	const n = Math.min(bytes.length, buf === null ? 0 : buf.length);
	for (let i = 0; i < n; i++) {
		buf[i] = bytes[i];
	}
	return n;
}

function go2jsRuntimeNothing() {
	return null;
}

function go2jsRuntimeZero() {
	return 0;
}

function go2jsRuntimeGC() {
	return null;
}

function go2jsRuntimeKeepAlive(value) {
	return null;
}

// go2jsGoexitSignal is what ends a goroutine that was told to stop. It is not a
// panic: it is thrown so that the deferred calls of the frames it leaves behind
// run on the way out, and the goroutine runner tells the two apart.
const go2jsGoexitSignal = {__go2js_goexit: true};

// go2jsRuntimeGoexit ends the goroutine that called it, which is what
// runtime.Goexit does. Every deferred call of the frames being left runs on the
// way out, and nothing after the call in that goroutine runs at all.
// go2jsRuntimeGosched hands the turn over to whatever else is runnable and comes
// back when the scheduler has nothing better to run, which is what a program
// asking to be scheduled again is asking for. It waits on nothing, so nothing
// wakes it: the scheduler that brings the goroutines that are runnable into it is
// what brings this one back.
function* go2jsRuntimeGosched() {
	yield* go2jsLetGoroutinesRun();
}

function go2jsRuntimeGoexit() {
	throw go2jsGoexitSignal;
}

// go2jsIsGoexit reports whether a thrown value is a goroutine being told to
// end rather than a panic, because the two are unwound the same way and only
// one of them is a failure.
function go2jsIsGoexit(thrown) {
	return thrown !== null && thrown !== undefined && thrown.__go2js_goexit === true;
}

// go2jsRuntimeFuncForPC names the function a program counter of the last
// runtime.Callers stands for, and is nothing when the counter is not one of
// them.
function go2jsRuntimeFuncForPC(programCounter) {
	// A counter handed out for a function value names that function directly,
	// while one from runtime.Callers names a frame of the last call.
	const named = go2jsFunctionNamesByPC.get(programCounter);

	if (named !== undefined) {
		return go2jsRuntimeFunc(named);
	}

	// A counter of zero names nothing at all, which Go reports as the absent
	// Func. A counter past the last frame names no function either, but it is a
	// counter a program may still hold, so it answers with an empty name.
	if (programCounter <= 0) {
		return null;
	}

	const frame = go2jsCallerFrames[programCounter - 1];

	if (frame === undefined) {
		return go2jsRuntimeFunc("");
	}

	return go2jsRuntimeFunc(frame.name);
}

function go2jsRuntimeVersion() {
	return "go2js";
}

let go2jsRuntimeMemProfileRate = 524288;

function go2jsRuntimeStackRecord() {
	return {
		__go2js_type: "runtime.StackRecord",
		Stack0: Array(32).fill(0),
	};
}

function go2jsRuntimeBlockProfileRecord() {
	const record = go2jsRuntimeStackRecord();

	record.__go2js_type = "runtime.BlockProfileRecord";
	record.Count = 0;
	record.Cycles = 0;
	record.StackRecord = go2jsRuntimeStackRecord();

	return record;
}

function go2jsRuntimeMemProfileRecord() {
	const record = go2jsRuntimeStackRecord();

	record.__go2js_type = "runtime.MemProfileRecord";
	record.AllocBytes = 0;
	record.FreeBytes = 0;
	record.AllocObjects = 0;
	record.FreeObjects = 0;

	return record;
}

function go2jsRuntimeCleanup() {
	return {__go2js_type: "runtime.Cleanup", stopped: false};
}

function go2jsRuntimePanicNilError() {
	return {__go2js_type: "runtime.PanicNilError", message: "panic called with nil argument"};
}

function go2jsRuntimePinner() {
	return {__go2js_type: "runtime.Pinner", pinned: []};
}

function go2jsRuntimeTypeAssertionError() {
	return {__go2js_type: "runtime.TypeAssertionError", message: "interface conversion"};
}

function go2jsRuntimeValue(value) {
	return typeof go2jsUnwrap === "function" ? go2jsUnwrap(value) : value;
}

function go2jsRuntimeCleanupStop(cleanup) {
	const held = go2jsRuntimeValue(cleanup);
	if (held !== null && held !== undefined) held.stopped = true;
	return null;
}

function go2jsRuntimeMemRecordInUseBytes(record) {
	const held = go2jsRuntimeValue(record);
	if (held === null || held === undefined) return 0;
	return Number(held.AllocBytes) - Number(held.FreeBytes);
}

function go2jsRuntimeMemRecordInUseObjects(record) {
	const held = go2jsRuntimeValue(record);
	if (held === null || held === undefined) return 0;
	return Number(held.AllocObjects) - Number(held.FreeObjects);
}

function go2jsRuntimeStackOf(record) {
	const held = go2jsRuntimeValue(record);
	const stack = held === null || held === undefined ? [] : held.Stack0;
	let count = 0;

	while (count < stack.length && Number(stack[count]) !== 0) count++;

	return go2jsSliceTyped("[]uintptr", stack.slice(0, count));
}

function go2jsRuntimePanicNilErrorText(value) {
	const held = go2jsRuntimeValue(value);
	return held === null || held === undefined ? "panic called with nil argument" : String(held.message);
}

function go2jsRuntimePinnerPin(pinner, pointer) {
	const held = go2jsRuntimeValue(pinner);
	if (held !== null && held !== undefined) held.pinned.push(pointer);
	return null;
}

function go2jsRuntimePinnerUnpin(pinner) {
	const held = go2jsRuntimeValue(pinner);
	if (held !== null && held !== undefined) held.pinned = [];
	return null;
}

function go2jsRuntimeTypeAssertionErrorText(value) {
	const held = go2jsRuntimeValue(value);
	return held === null || held === undefined ? "interface conversion" : String(held.message);
}

function go2jsRuntimeAddCleanup(ptr, cleanup, arg) {
	return go2jsRuntimeCleanup();
}

function go2jsRuntimeProfile(records) {
	return [0, true];
}

function go2jsRuntimeCPUProfile() {
	throw new Error("CPUProfile no longer available");
}

function go2jsRuntimeReadTrace() {
	return [];
}`
}

func init() {
	extendedStdlibFuncs()
	moreStdlibFuncs()

	functions := make(map[string]string, len(runtimeFuncs)+len(runtimeConstants)+len(runtimePlainTypes))

	for name, value := range runtimeFuncs {
		functions[name] = value
	}

	for name := range runtimeConstants {
		functions[name] = ""
	}

	for _, name := range runtimePlainTypes {
		functions[name] = ""
	}

	stdlibFuncMaps["runtime"] = functions
	supportedStdlibPackages["runtime"] = funcSet(functions)

	for name, value := range runtimeConstants {
		packageConstants["runtime."+name] = value
	}

	packageVarValues["runtime.MemProfileRate"] = "go2jsRuntimeMemProfileRate"
	packageVarTypes["runtime.MemProfileRate"] = "int"

	for key, constructor := range runtimeTypeConstructors {
		packageTypes[key] = constructor
	}

	packageTypeNew["runtime.MemStats"] = true

	for typeName, methods := range runtimeTypeMethods {
		for method, helper := range methods {
			if syncMethodHelpers[typeName] == nil {
				syncMethodHelpers[typeName] = map[string]string{}
			}
			syncMethodHelpers[typeName][method] = helper
		}
	}
}

var runtimeTypeConstructors = map[string]string{
	"runtime.BlockProfileRecord": "go2jsRuntimeBlockProfileRecord",
	"runtime.MemStats":           "MemStats",
	"runtime.Cleanup":            "go2jsRuntimeCleanup",
	"runtime.MemProfileRecord":   "go2jsRuntimeMemProfileRecord",
	"runtime.PanicNilError":      "go2jsRuntimePanicNilError",
	"runtime.Pinner":             "go2jsRuntimePinner",
	"runtime.StackRecord":        "go2jsRuntimeStackRecord",
	"runtime.TypeAssertionError": "go2jsRuntimeTypeAssertionError",
}

var runtimeTypeMethods = map[string]map[string]string{
	"runtime.BlockProfileRecord": {
		"Stack": "go2jsRuntimeStackOf",
	},
	"runtime.Cleanup": {
		"Stop": "go2jsRuntimeCleanupStop",
	},
	"runtime.MemProfileRecord": {
		"InUseBytes":   "go2jsRuntimeMemRecordInUseBytes",
		"InUseObjects": "go2jsRuntimeMemRecordInUseObjects",
		"Stack":        "go2jsRuntimeStackOf",
	},
	"runtime.PanicNilError": {
		"Error":        "go2jsRuntimePanicNilErrorText",
		"RuntimeError": "go2jsRuntimeNothing",
	},
	"runtime.Pinner": {
		"Pin":   "go2jsRuntimePinnerPin",
		"Unpin": "go2jsRuntimePinnerUnpin",
	},
	"runtime.StackRecord": {
		"Stack": "go2jsRuntimeStackOf",
	},
	"runtime.TypeAssertionError": {
		"Error":        "go2jsRuntimeTypeAssertionErrorText",
		"RuntimeError": "go2jsRuntimeNothing",
	},
}
