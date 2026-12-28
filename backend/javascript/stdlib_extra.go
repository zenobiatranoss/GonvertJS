package javascript

func pathRuntimeSource() string {
	return `
function go2jsPathClean(value) {
	const path = go2jsStringify(value);

	if (path === "") {
		return ".";
	}

	const rooted = path.startsWith("/");
	const parts = path.split("/");
	const out = [];

	for (const part of parts) {
		if (part === "" || part === ".") {
			continue;
		}

		if (part === "..") {
			if (out.length > 0 && out[out.length - 1] !== "..") {
				out.pop();
			} else if (!rooted) {
				out.push("..");
			}

			continue;
		}

		out.push(part);
	}

	const joined = out.join("/");

	if (rooted) {
		return "/" + joined;
	}

	return joined === "" ? "." : joined;
}

function go2jsPathBase(value) {
	const path = go2jsPathClean(value);

	if (path === "/" || path === ".") {
		return path === "/" ? "/" : ".";
	}

	const index = path.lastIndexOf("/");

	return index === -1 ? path : path.slice(index + 1);
}

function go2jsPathDir(value) {
	const path = go2jsPathClean(value);

	if (path === "/" || path === ".") {
		return ".";
	}

	const index = path.lastIndexOf("/");

	if (index === -1) {
		return ".";
	}

	if (index === 0) {
		return "/";
	}

	return path.slice(0, index);
}

function go2jsPathExt(value) {
	const base = go2jsPathBase(value);
	const index = base.lastIndexOf(".");

	if (index <= 0) {
		return "";
	}

	return base.slice(index);
}

function go2jsPathJoin(...parts) {
	return go2jsPathClean(
		parts
			.filter(part => part !== null && part !== undefined && String(part) !== "")
			.map(part => String(part))
			.join("/"),
	);
}

function go2jsPathIsAbs(value) {
	return go2jsStringify(value).startsWith("/");
}

function go2jsPathSplit(value) {
	const path = go2jsStringify(value);
	const index = path.lastIndexOf("/");

	if (index === -1) {
		return ["", path];
	}

	return [path.slice(0, index + 1), path.slice(index + 1)];
}
`
}

func bufioRuntimeSource() string {
	return `
function go2jsBufioText(source) {
	source = go2jsUnwrap(source);

	if (source !== null && source !== undefined && typeof source.__go2js_text === "string") {
		return source.__go2js_text;
	}

	// A byte reader keeps the numbers it reads as bytes, which spell the text a
	// reader over it would read the same way they do for a string reader.
	if (source !== null && source !== undefined && source.__go2js_bytes) {
		return go2jsBytesToString(source.__go2js_bytes);
	}

	// A reader or a scanner reads from what it is given, which for a file is
	// the text left in it. What it read is kept on the source, so that reading
	// it twice reads it once.
	if (source !== null && source !== undefined && typeof source.__go2js_readAll === "function") {
		const text = go2jsBufioTextOf(source.__go2js_readAll());

		source.__go2js_text = text;

		return text;
	}

	// A buffer keeps the text it reads from as bytes, so what a reader reads is
	// what those bytes spell rather than the shape of the buffer holding them.
	if (source !== null && source !== undefined && typeof source.String === "function" &&
		source.data !== undefined) {
		const text = source.String();

		source.__go2js_text = text;

		return text;
	}

	return go2jsStringify(source);
}

// go2jsBufioTextOf is the text a read stands for, which is a string once the
// bytes it was read into have been spelled out.
function go2jsBufioTextOf(value) {
	if (typeof value === "string") {
		return value;
	}

	if (value !== null && value !== undefined && typeof value.String === "function") {
		return value.String();
	}

	return go2jsBytesToString(value);
}

// go2jsBufioSeparator is the text a reader is asked to read up to, which a rune
// names as much as a string of it does.
function go2jsBufioSeparator(separator) {
	if (typeof separator === "number") {
		return String.fromCodePoint(separator);
	}

	if (separator !== null && separator !== undefined && separator.value !== undefined) {
		return go2jsBufioSeparator(separator.value);
	}

	return go2jsStringify(separator);
}

// go2jsBufioNewReaderSize reads through a buffer of at least the size wanted,
// though the buffer here is only a way of reading, so a size is accepted and
// the reader it makes is the same reader, the way Go's reader of a given size
// reads the same things a reader of any other size does.
function go2jsBufioNewReaderSize(source, size) {
	const wanted = Math.trunc(Number(size));

	return go2jsBufioNewReader(source, wanted > 0 ? wanted : 4096);
}

// go2jsBufioRawPuller gives back a function that reads one more chunk from a
// reader that only knows how to Read (a section of a file, a reader the program
// wrote) and appends it, as the bytes it came as, to the list it is given. it
// answers false once there is nothing more. reading in chunks, when the reader
// is asked for something, matters: a decoder that reads a stream of chunks
// through a buffer must not have the rest of the stream pulled out from under it.
// null says this is not such a reader.
function go2jsBufioRawPuller(source, size) {
	const inner = go2jsUnwrap(source);

	if (inner === null || inner === undefined || typeof inner !== "object") {
		return null;
	}

	if (typeof inner.__go2js_text === "string" || inner.__go2js_bytes || typeof inner.__go2js_readAll === "function") {
		return null;
	}

	if (typeof inner.String === "function" && inner.data !== undefined) {
		return null;
	}

	if (typeof inner.Read !== "function") {
		return null;
	}

	let done = false;

	return function* (into) {
		while (!done) {
			const chunk = new Array(size).fill(0);
			const result = yield* go2jsCallMethodGen(inner, "Read", chunk);
			const read = Array.isArray(result) ? Number(result[0]) : Number(result);
			const failure = Array.isArray(result) ? result[1] : null;

			for (let i = 0; i < read; i++) {
				into.push(chunk[i]);
			}

			if ((failure !== null && failure !== undefined) || (read <= 0 && !(failure === null || failure === undefined))) {
				done = true;
			}

			if (read > 0) {
				return true;
			}

			if (failure === null || failure === undefined) {
				// a read of nothing and no error: ask again would never end for a
				// reader that is broken, so it is taken as the end.
				done = true;
			}
		}

		return false;
	};
}

function go2jsBufioNewReader(source, size) {
	let bytes = [];
	let pull = go2jsBufioRawPuller(source, Math.max(16, Math.trunc(Number(size)) || 4096));

	if (pull === null) {
		bytes = go2jsStringToBytes(go2jsBufioText(source));
	}

	let bufferSize = Math.trunc(Number(size));

	if (!(bufferSize > 0)) {
		bufferSize = 4096;
	} else if (bufferSize < 16) {
		bufferSize = 16;
	}

	let position = 0;
	let buffered = 0;
	let unreadByteAllowed = false;
	let unreadRuneAllowed = false;
	let lastRuneSize = 0;

	// the reads that may have to wait for a peer (a connection, a pipe) are
	// generators, so that the goroutine that waits hands its turn over instead
	// of holding the one thread while the goroutine it waits for cannot run.
	function* fillBufferGen() {
		if (buffered > 0) {
			return;
		}

		if (position >= bytes.length && pull !== null && !(yield* pull(bytes))) {
			pull = null;
		}

		if (position >= bytes.length) {
			return;
		}

		buffered = Math.min(bufferSize, bytes.length - position);
	}

	function fillBuffer() {
		go2jsRunNow(fillBufferGen());
	}

	function loadAll() {
		while (pull !== null) {
			if (!go2jsRunNow(pull(bytes))) {
				pull = null;
			}
		}

		buffered = bytes.length - position;
	}

	function consume(count) {
		position += count;
		buffered = Math.max(0, buffered - count);
	}

	// findSeparatorGen reads only as far as the separator, since a connection
	// that is still open has no end to read up to.
	function* findSeparatorGen(separator) {
		const want = go2jsStringToBytes(go2jsBufioSeparator(separator));

		for (;;) {
			let found = want.length === 0;

			if (!found) {
				walk: for (let at = position; at + want.length <= bytes.length; at++) {
					for (let index = 0; index < want.length; index++) {
						if (bytes[at + index] !== want[index]) {
							continue walk;
						}
					}

					found = true;
					break;
				}
			}

			if (found || pull === null) {
				break;
			}

			if (!(yield* pull(bytes))) {
				pull = null;
			}
		}

		buffered = bytes.length - position;

		return findSeparator(separator, true);
	}

	function findSeparator(separator, loaded) {
		if (!loaded && pull !== null) {
			loadAll();
		}

		const needle = go2jsStringToBytes(go2jsBufioSeparator(separator));
		const window = bytes.slice(position, position + buffered);
		let stop = -1;

		if (needle.length === 0) {
			stop = position;
		} else {
			walk: for (let at = 0; at + needle.length <= window.length; at++) {
				for (let index = 0; index < needle.length; index++) {
					if (window[at + index] !== needle[index]) {
						continue walk;
					}
				}

				stop = position + at;
				break;
			}
		}

		return stop;
	}

	function* fill(target) {
		const slot = go2jsBytesReadSlot(target);

		if (!slot) {
			return [0, null];
		}

		yield* fillBufferGen();

		if (buffered <= 0) {
			return [0, go2jsIOEOF()];
		}

		const count = Math.min(slot.length, buffered);

		for (let index = 0; index < count; index++) {
			go2jsBytesStoreByte(target, index, bytes[position + index]);
		}

		consume(count);
		unreadByteAllowed = true;
		unreadRuneAllowed = false;

		return [count, null];
	}

	return {
		Read: fill,
		Size() {
			return bufferSize;
		},
		Reset(target) {
			pull = go2jsBufioRawPuller(target, bufferSize);
			bytes = pull === null ? go2jsStringToBytes(go2jsBufioText(target)) : [];
			position = 0;
			buffered = 0;
			unreadByteAllowed = false;
			unreadRuneAllowed = false;
			lastRuneSize = 0;

			return null;
		},
		*ReadByte() {
			yield* fillBufferGen();

			if (buffered <= 0) {
				return [0, go2jsIOEOF()];
			}

			const value = bytes[position];
			consume(1);
			unreadByteAllowed = true;
			unreadRuneAllowed = false;

			return [value, null];
		},
		UnreadByte() {
			if (!unreadByteAllowed || position <= 0) {
				return go2jsErrorsNew("bufio: invalid use of UnreadByte");
			}

			position--;
			buffered++;
			unreadByteAllowed = false;
			unreadRuneAllowed = false;

			return null;
		},
		*ReadRune() {
			yield* fillBufferGen();

			if (buffered <= 0) {
				unreadByteAllowed = false;
				unreadRuneAllowed = false;

				return [0, 0, go2jsIOEOF()];
			}

			const decoded = go2jsDecodeUTF8Rune(bytes, position);
			const runeSize = decoded[1];

			consume(runeSize);
			lastRuneSize = runeSize;
			unreadByteAllowed = true;
			unreadRuneAllowed = true;

			return [decoded[0], runeSize, null];
		},
		UnreadRune() {
			if (!unreadRuneAllowed || position <= 0) {
				return go2jsErrorsNew("bufio: invalid use of UnreadRune");
			}

			position -= lastRuneSize;
			buffered += lastRuneSize;
			unreadByteAllowed = false;
			unreadRuneAllowed = false;

			return null;
		},
		Buffered() {
			return buffered;
		},
		Peek(count) {
			count = Math.trunc(Number(count));

			if (count < 0) {
				return [null, go2jsErrorsNew("bufio: negative count")];
			}

			loadAll();

			if (count > buffered) {
				return [bytes.slice(position, position + buffered), go2jsIOEOF()];
			}

			return [bytes.slice(position, position + count), null];
		},
		*ReadString(separator) {
			const stop = yield* findSeparatorGen(separator);

			if (stop === -1) {
				const chunk = bytes.slice(position, position + buffered);
				consume(buffered);
				unreadByteAllowed = true;
				unreadRuneAllowed = false;

				return [new TextDecoder().decode(Uint8Array.from(chunk)), go2jsIOEOF()];
			}

			const needle = go2jsStringToBytes(go2jsBufioSeparator(separator));
			const end = stop + needle.length;
			const chunk = bytes.slice(position, end);

			consume(end - position);
			unreadByteAllowed = true;
			unreadRuneAllowed = false;

			return [new TextDecoder().decode(Uint8Array.from(chunk)), null];
		},
		*ReadLine() {
			yield* fillBufferGen();

			if (buffered <= 0) {
				return [null, false, go2jsIOEOF()];
			}

			const stop = yield* findSeparatorGen("\n");
			let end = stop;

			if (stop === -1) {
				end = position + buffered;
			}

			const chunk = bytes.slice(position, end);
			const line = chunk[chunk.length - 1] === 13 ? chunk.slice(0, -1) : chunk;

			consume(end - position + (stop === -1 ? 0 : 1));
			unreadByteAllowed = true;
			unreadRuneAllowed = false;

			return [line, false, null];
		},
		Discard(count) {
			count = Math.trunc(Number(count));

			if (count < 0) {
				return [0, go2jsErrorsNew("bufio: negative count")];
			}

			loadAll();
			const skipped = Math.min(count, buffered);

			consume(skipped);
			unreadByteAllowed = false;
			unreadRuneAllowed = false;

			return [skipped, skipped < count ? go2jsIOEOF() : null];
		},
		*ReadSlice(separator) {
			const stop = yield* findSeparatorGen(separator);

			if (stop === -1) {
				const chunk = bytes.slice(position, position + buffered);
				consume(buffered);
				unreadByteAllowed = true;
				unreadRuneAllowed = false;

				return [chunk, go2jsIOEOF()];
			}

			const needle = go2jsStringToBytes(go2jsBufioSeparator(separator));
			const end = stop + needle.length;
			const chunk = bytes.slice(position, end);

			consume(end - position);
			unreadByteAllowed = true;
			unreadRuneAllowed = false;

			return [chunk, null];
		},
		*ReadBytes(separator) {
			return yield* this.ReadSlice(separator);
		},
	};
}

// go2jsBufioNewWriterSize writes through a buffer of at least the size wanted,
// though the buffer here is only a way of writing, so a size is accepted and
// the writer it makes is the same writer, the way Go's writer of a given size
// writes the same things a writer of any other size does.
function go2jsBufioNewWriterSize(destination, size) {
	const wanted = Math.trunc(Number(size));

	return go2jsBufioNewWriterWithSize(destination, wanted > 0 ? wanted : 4096);
}

function go2jsBufioNewWriter(destination) {
	return go2jsBufioNewWriterWithSize(destination, 4096);
}

function go2jsBufioNewWriterWithSize(destination, size) {
	let target = go2jsUnwrap(destination);
	// what is held is a list of bytes. holding it as a string turned a byte
	// like 169 into the two bytes of the rune it would be, which ruined
	// anything binary (compress/lzw, archive writers) written through here.
	let pending = [];

	function hold(list) {
		for (let i = 0; i < list.length; i++) {
			pending.push(Number(list[i]) & 255);
		}
	}

	function held() {
		return pending.length;
	}

	// hands bytes to whatever is being written to and says whether it worked
	function emit(bytes) {
		let written;
		if (target !== null && target !== undefined && typeof target.write === "function") {
			written = go2jsWriteDestination(target, go2jsBytesToString(bytes));
		} else {
			written = go2jsWriteDestination(target, null, bytes);
		}

		return Array.isArray(written) ? written[1] : null;
	}

	function flush() {
		if (pending.length === 0) {
			return null;
		}

		const bytes = pending;
		pending = [];

		return emit(bytes);
	}

	// the way Go's writer fills its buffer: whatever fits is held, a full
	// buffer goes out, and a write bigger than the whole buffer is passed
	// straight through when there is nothing held in front of it
	function put(list, direct) {
		let done = 0;

		while (list.length - done > size - pending.length) {
			if (pending.length === 0 && direct) {
				const failure = emit(list.slice(done));

				if (failure !== null) {
					return [done, failure];
				}

				return [list.length, null];
			}

			const room = size - pending.length;
			hold(list.slice(done, done + room));
			done += room;

			const failure = flush();

			if (failure !== null) {
				return [done, failure];
			}
		}

		hold(list.slice(done));

		return [list.length, null];
	}

	return {
		Write: function (chunk) {
			return put(go2jsToArray(chunk), true);
		},
		WriteString: function (chunk) {
			// a string only skips the buffer when what is written to can take
			// a string itself, which is how Go's writer decides it too
			const direct = target !== null && target !== undefined && typeof target.WriteString === "function";

			return put(go2jsStringToBytes(go2jsStringify(chunk)), direct);
		},
		WriteRune: function (value) {
			const bytes = go2jsStringToBytes(String.fromCodePoint(Number(value)));

			if (size - pending.length < 4) {
				const failure = flush();

				if (failure !== null) {
					return [0, failure];
				}
			}

			return put(bytes, false);
		},
		WriteByte: function (value) {
			if (size - pending.length <= 0) {
				const failure = flush();

				if (failure !== null) {
					return failure;
				}
			}

			pending.push(Number(value) & 255);

			return null;
		},
		Reset: function (target) {
			destination = go2jsUnwrap(target);
			pending = [];

			return null;
		},
		Buffered: held,
		Available: function () {
			return Math.max(0, size - held());
		},
		Size: function () {
			return size;
		},
		// Flushing says whether what was held got out, which is the one thing
		// about the writing that can go wrong.
		Flush: function () {
			return flush();
		},
	};
}

// go2jsBufioNewReadWriter makes one value with the reader and the writer a
// program handed over. The methods of both ends are reached through the one
// value, the way the embedded fields of a Go ReadWriter promote them.
function go2jsBufioNewReadWriter(reader, writer) {
	const input = go2jsUnwrap(reader);
	const output = go2jsUnwrap(writer);
	const combined = {
		__go2js_type_name: "*bufio.ReadWriter",
		Reader: input,
		Writer: output
	};

	for (const part of [input, output]) {
		if (part === null || part === undefined) {
			continue;
		}

		for (const name of Object.keys(part)) {
			if (typeof part[name] === "function" && typeof combined[name] !== "function") {
				combined[name] = part[name].bind(part);
			}
		}
	}

	return combined;
}

// go2jsBufioNewScanner reads through everything the reader has and hands it out
// a piece at a time, the piece being whatever the split function it is given
// says one is. The split function is one of the package's own until a program
// asks for another, which is the way Go starts a scanner too.
function go2jsBufioNewScanner(source) {
	// A source that can be read from (a connection, a pipe) is read as the
	// scanner asks for more, since waiting for all of it would wait for ever on
	// one that never ends. Text already in hand is all there is from the start.
	let pull = go2jsBufioRawPuller(source, 4096);
	const bytes = pull === null ? go2jsStringToBytes(go2jsBufioText(source)) : [];
	let atEOF = pull === null;
	let position = 0;
	let token = null;
	let err = null;
	let split = go2jsBufioScanLines;
	let maxTokenSize = 65536;

	return {
		Split: function (fn) {
			if (typeof fn === "function") {
				split = fn;
			}

			return null;
		},
		Scan: function* () {
			for (;;) {
				if (position > 8192) {
					bytes.splice(0, position);
					position = 0;
				}

				if (position < bytes.length || atEOF) {
					const rest = bytes.slice(position);
					const result = split(rest, atEOF);
					const advance = Number(result[0]) || 0;
					const piece = result[1];
					const failure = result[2];

					if (failure !== null && failure !== undefined) {
						err = failure;

						return false;
					}

					position += advance;

					if (piece !== null && piece !== undefined) {
						token = piece;

						return true;
					}

					if (atEOF) {
						return false;
					}

					if (advance > 0) {
						continue;
					}
				}

				if (!(yield* pull(bytes))) {
					atEOF = true;
				}
			}
		},
		Text: function () {
			return token === null ? "" : go2jsBufioBytesToString(token);
		},
		Bytes: function () {
			return token === null ? [] : token;
		},
		Buffer: function (buffer, maximum) {
			const limit = Math.trunc(Number(maximum));

			if (limit > maxTokenSize) {
				maxTokenSize = limit;
			}

			return null;
		},
		Err: function () {
			return err;
		},
	};
}

// go2jsBufioBytesToString is the text the bytes of a token stand for.
function go2jsBufioBytesToString(bytes) {
	return go2jsBytesToString(go2jsToArray(bytes));
}

// go2jsBufioDropCR takes a carriage return off the end of a line, which is what
// a line ending in the two characters of a Windows line ending leaves over.
function go2jsBufioDropCR(bytes) {
	if (bytes.length > 0 && bytes[bytes.length - 1] === 13) {
		return bytes.slice(0, -1);
	}

	return bytes;
}

// go2jsBufioRuneAt reads one rune out of a run of UTF-8 bytes, answering the
// rune and how many bytes it took. A byte that cannot begin or continue a rune
// stands for the replacement rune and is one byte long, the way Go reads it.
function go2jsBufioRuneAt(bytes, index) {
	const first = bytes[index] & 255;

	if (first < 128) {
		return [first, 1];
	}

	const continuations = count => {
		let rune = first & (255 >> (count + 1));

		for (let offset = 1; offset < count; offset++) {
			const next = bytes[index + offset];

			if (next === undefined || (next & 192) !== 128) {
				return null;
			}

			rune = (rune << 6) | (next & 63);
		}

		return rune;
	};

	if (first >= 240) {
		const rune = continuations(4);

		if (rune !== null && rune >= 65536) {
			return [rune, 4];
		}
	} else if (first >= 224) {
		const rune = continuations(3);

		if (rune !== null && rune >= 2048) {
			return [rune, 3];
		}
	} else if (first >= 192) {
		const rune = continuations(2);

		if (rune !== null && rune >= 128) {
			return [rune, 2];
		}
	}

	return [65533, 1];
}

// go2jsBufioIsSpace reports whether a rune is one Go calls a space, which is a
// rune a word is told apart by when a scanner splits on words.
function go2jsBufioIsSpace(rune) {
	if (rune === 32 || (rune >= 9 && rune <= 13) || rune === 133 || rune === 160) {
		return true;
	}

	if (rune < 0x2000) {
		return false;
	}

	return (rune >= 0x2000 && rune <= 0x200a) || rune === 0x2028 || rune === 0x2029 ||
		rune === 0x202f || rune === 0x205f || rune === 0x3000 || rune === 0x1680 ||
		rune === 0xfeff;
}

// go2jsBufioScanLines is bufio.ScanLines: one token for each line, with a
// carriage return before the newline dropped.
function go2jsBufioScanLines(data, atEOF) {
	const bytes = go2jsToArray(data);

	if (atEOF && bytes.length === 0) {
		return [0, null, null];
	}

	for (let index = 0; index < bytes.length; index++) {
		if (bytes[index] === 10) {
			return [index + 1, go2jsBufioDropCR(bytes.slice(0, index)), null];
		}
	}

	if (atEOF) {
		return [bytes.length, go2jsBufioDropCR(bytes), null];
	}

	return [0, null, null];
}

// go2jsBufioScanWords is bufio.ScanWords: one token for each run of characters
// that are not spaces.
function go2jsBufioScanWords(data, atEOF) {
	const bytes = go2jsToArray(data);

	if (atEOF && bytes.length === 0) {
		return [0, null, null];
	}

	let start = 0;

	while (start < bytes.length) {
		const rune = go2jsBufioRuneAt(bytes, start);

		if (!go2jsBufioIsSpace(rune[0])) {
			break;
		}

		start += rune[1];
	}

	if (start >= bytes.length) {
		if (atEOF) {
			return [bytes.length, null, null];
		}

		return [0, null, null];
	}

	let end = start;

	while (end < bytes.length) {
		const rune = go2jsBufioRuneAt(bytes, end);

		if (go2jsBufioIsSpace(rune[0])) {
			break;
		}

		end += rune[1];
	}

	if (start < end) {
		return [end, bytes.slice(start, end), null];
	}

	if (atEOF) {
		return [bytes.length, null, null];
	}

	return [0, null, null];
}

// go2jsBufioScanBytes is bufio.ScanBytes: one token for each byte.
function go2jsBufioScanBytes(data, atEOF) {
	const bytes = go2jsToArray(data);

	if (bytes.length === 0) {
		return [0, null, null];
	}

	return [1, [bytes[0] & 255], null];
}

// go2jsBufioScanRunes is bufio.ScanRunes: one token for each rune.
function go2jsBufioScanRunes(data, atEOF) {
	const bytes = go2jsToArray(data);

	if (bytes.length === 0) {
		return [0, null, null];
	}

	const rune = go2jsBufioRuneAt(bytes, 0);

	return [rune[1], bytes.slice(0, rune[1]), null];
}
`
}

func randRuntimeSource() string {
	return `
// The package functions of math/rand read from one generator, the same shape a
// source made out of a number is, so a program that seeds the package draws the
// same run of numbers it would draw from the Go runtime. The generator starts
// from a number no one can guess at rather than from a fixed one, the way Go
// 1.20 onwards starts it, unless the program calls Seed to fix it.
let go2jsRandDefaultSource = null;
let go2jsRandPackageRand = null;

function go2jsRandDebugFlag(name) {
	const setting = typeof process !== "undefined" && process.env && process.env.GODEBUG ? process.env.GODEBUG : "";

	for (const part of setting.split(",")) {
		const split = part.indexOf("=");

		if (split > 0 && part.slice(0, split) === name) {
			return part.slice(split + 1);
		}
	}

	return "";
}

function go2jsRandDefault() {
	if (go2jsRandDefaultSource === null) {
		const fixed = go2jsRandDebugFlag("randautoseed") === "0" ? 1 : (Date.now() + (Math.random() * 0x7fffffff)) >>> 0;
		go2jsRandDefaultSource = go2jsRandNewSource(fixed);
	}

	return go2jsRandDefaultSource;
}

// Seed answers the Go of the installed runtime, where the top-level Seed is a
// no-op unless the program asks for the old behavior with GODEBUG.
function go2jsRandSeed(value) {
	if (go2jsRandDebugFlag("randseednop") !== "0") {
		return;
	}

	go2jsRandDefaultSource = go2jsRandNewSource(value);
	go2jsRandPackageRand = null;
}

function go2jsRandPackageObject() {
	if (go2jsRandPackageRand === null) {
		go2jsRandPackageRand = go2jsRandNew(go2jsRandDefault());
	}

	return go2jsRandPackageRand;
}

function go2jsRandInt63() {
	return go2jsRandInt63Of(go2jsRandDefault());
}

function go2jsRandInt31() {
	return go2jsRandSourceInt31(go2jsRandDefault());
}

function go2jsRandInt31n(limit) {
	return go2jsRandSourceInt31n(go2jsRandDefault(), limit);
}

function go2jsRandInt63n(limit) {
	return go2jsRandSourceInt63n(go2jsRandDefault(), limit);
}

function go2jsRandIntn(limit) {
	return go2jsRandSourceIntnOf(go2jsRandDefault(), limit);
}

function go2jsRandInt() {
	return go2jsRandInt63Of(go2jsRandDefault());
}

function go2jsRandFloat64() {
	return go2jsRandFloat64Of(go2jsRandDefault());
}

function go2jsRandExpFloat64() {
	return go2jsRandExpFloat64Of(go2jsRandDefault());
}

function go2jsRandNormFloat64() {
	return go2jsRandNormFloat64Of(go2jsRandDefault());
}

function go2jsRandReadPackage(buffer) {
	return go2jsRandRead(go2jsRandPackageObject(), buffer);
}

function go2jsRandShuffle(n, swap) {
	n = Math.trunc(Number(n));

	if (n < 0) {
		go2jsPanic("invalid argument to Shuffle");
	}

	// A shuffle too big for the fast draw is drawn with the wider source, and
	// every shuffle below that with the same fast draw Go uses, so the set ends
	// up in the order the Go runtime would put it in.
	let index = n - 1;

	for (; index > 2147483646; index--) {
		const j = Number(go2jsRandSourceInt63n(go2jsRandDefault(), index + 1));
		go2jsCallNow(swap, null, [index, j]);
	}

	for (; index > 0; index--) {
		const j = go2jsRandFastInt31n(go2jsRandDefault(), index + 1);
		go2jsCallNow(swap, null, [index, j]);
	}
}

`
}

func cmpRuntimeSource() string {
	return `
function go2jsCmpCompare(a, b) {
	if (a < b) {
		return -1;
	}

	if (a > b) {
		return 1;
	}

	return 0;
}

function go2jsCmpLess(a, b) {
	return go2jsCmpCompare(a, b) < 0;
}

function go2jsCmpOr(...values) {
	for (const value of values) {
		if (value !== 0 && value !== "" && value !== false) {
			return value;
		}
	}

	return 0;
}

`
}

func errorsRuntimeSource() string {
	return `
function go2jsEncodingHex(value) {
	const bytes = Array.isArray(value) ? value : go2jsStringToBytes(go2jsStringify(value));
	let out = "";

	for (const byte of bytes) {
		out += byte.toString(16).toUpperCase().padStart(2, "0");
	}

	return out;
}
`
}
