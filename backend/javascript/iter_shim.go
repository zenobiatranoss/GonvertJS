package javascript

// iterFuncs are the functions of iter. The sequence types Seq and Seq2 are
// ordinary function types, and a sequence itself is a function that calls a
// yield callback, so the two constructors are the whole of what has to run.
var iterFuncs = map[string]string{
	"Pull":  "go2jsIterPull",
	"Pull2": "go2jsIterPull2",
}

func init() {
	stdlibFuncMaps["iter"] = iterFuncs
	stdlibPkgAliases["iter"] = []string{"iter"}
	supportedStdlibPackages["iter"] = funcSet(iterFuncs)

	// A sequence type is a function type with a name. A value of one is a
	// function value, so the zero value is the absent function rather than a
	// struct, and the name is kept so a declaration of one compiles.
	for _, name := range []string{"Seq", "Seq2"} {
		reportOnlyTypes["iter."+name] = ""
	}
}

// iterRuntimeSource drives a push sequence one value at a time. A sequence that
// the emitter wrote as a generator is resumed for each value, and the yield
// callback hands the value back through a marker that only this driver reads.
// A sequence that is a plain function is run once into a buffer, since it has
// no point at which it can be suspended.
func iterRuntimeSource() string {
	return /* js */ `
function go2jsIterIsGenerator(value) {
	return value !== null && value !== undefined && value.constructor !== undefined &&
		value.constructor.name === "GeneratorFunction";
}

function go2jsIterPull(seq) {
	const started = go2jsIterStart(seq, 1);
	let finished = false;

	const next = function* () {
		if (finished) {
			return [go2jsIterZero(started, 0), false];
		}

		const step = yield* started.next();

		if (step.done) {
			finished = true;
			return [go2jsIterZero(started, 0), false];
		}

		started.last = step.value;

		return [step.value, true];
	};

	const stop = function () {
		if (!finished) {
			finished = true;
			started.stop();
		}
	}; 

	return [next, stop];
}

function go2jsIterPull2(seq) {
	const started = go2jsIterStart(seq, 2);
	let finished = false;

	const next = function* () {
		if (finished) {
			return [go2jsIterZero(started, 0), go2jsIterZero(started, 1), false];
		}
		  

		const step = yield* started.next();

		if (step.done) {
			finished = true;
			return [go2jsIterZero(started, 0), go2jsIterZero(started, 1), false];
		}
      
		started.last = step.value;

		return [step.value[0], step.value[1], true];
	};

	const stop = function () {
		if (!finished) {
			finished = true;
			started.stop();
		}
	};

	return [next, stop];
}

// go2jsIterStart brings a sequence to the point where one value can be pulled.
// The yield callback of a generator sequence is a generator too: its marker is
// the value the sequence is waiting to hand over, and the answer it returns is
// whether the sequence should carry on.
function go2jsIterStart(seq, width) {
	if (seq === null || seq === undefined) {
		return {
			width: width,
			next: function* () { return {done: true}; },
			stop: function () {},
		};
	}

	if (!go2jsIterIsGenerator(seq)) {
		const values = [];
		go2jsCallNow(seq, null, [function (...items) {
			values.push(width === 1 ? items[0] : [items[0], items[1]]);
			return true;
		}]);

		let at = 0;

		return {
			width: width,
			next: function* () {
				if (at >= values.length) {
					return {done: true};
				}
				return {done: false, value: values[at++]};
			},
			stop: function () { at = values.length; },
		};
	}
	
	const callback = function* (...items) {
		return yield {__go2js_iter_value: true, items: items};
	};

	const iterator = go2jsCall(seq, null, [callback]);
	let resume = true;
	let ended = false;

	return {
		width: width,
		next: function* () {
			while (!ended) {
				const step = iterator.next(resume);
				resume = true;

				if (step.done) {
					ended = true;
					return {done: true};
				}

				if (step.value !== null && step.value !== undefined && step.value.__go2js_iter_value === true) {
					const items = step.value.items;
					return {done: false, value: width === 1 ? items[0] : [items[0], items[1]]};
				}
			}

			return {done: true};
		},
		stop: function () {
			if (!ended) {
				ended = true;
				try {
					iterator.next(false);
				} catch (error) {
					// A sequence that has already finished has nothing to stop.
				}
			}
		},
	};
}
 
// go2jsIterZero is the zero value of the kind of value the sequence has been
// handing over, which is what a pull asks for once the sequence is done. The
// exact type is not carried by a function value, so a sequence that yielded
// nothing at all has no zero to give back.
function go2jsIterZero(started, index) {
	let value = started === null || started === undefined ? undefined : started.last;
	const width = started === null || started === undefined ? 1 : started.width;

	if (width === 2 && Array.isArray(value)) {
		value = index === 1 ? value[1] : value[0];
	}

	if (typeof value === "number" || typeof value === "bigint") {
		return 0;
	}

	if (typeof value === "string") {
		return "";
	}

	if (typeof value === "boolean") {
		return false;
	}

	return undefined;
}
`
}
