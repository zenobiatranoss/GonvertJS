package javascript

func init() {
	for _, key := range []string{"csv.Reader", "csv.Writer", "csv.ParseError"} {
		packageTypes[key] = "go2jsCSV" + key[len("csv."):] + "Zero"
	}

	sentinels := map[string]string{
		"ErrBareQuote":     "go2jsCSVErrorBareQuote()",
		"ErrQuote":         "go2jsCSVErrorQuote()",
		"ErrFieldCount":    "go2jsCSVErrorFieldCount()",
		"ErrTrailingComma": "go2jsCSVErrorTrailingComma()",
	}

	for name, value := range sentinels {
		key := "csv." + name
		packageConstants[key] = value
	}
}

func csvRuntimeSource() string {
	return `
// go2jsCSVByteLen counts the bytes a piece of text occupies, which is what the
// line and column of a parse error are measured in.
function go2jsCSVByteLen(text) {
	return go2jsStringToBytes(String(text)).length;
}

function go2jsCSVString(value) {
	if (value === null || value === undefined) {
		return "";
	}

	if (typeof value === "string") {
		return value;
	}

	if ((value.__go2js_interface === true || value.__go2js_typed === true) && value.value !== value) {
		return go2jsCSVString(value.value);
	}

	return go2jsStringify(value);
}

function go2jsCSVCodePoint(value) {
	if (typeof value === "number" || typeof value === "bigint") {
		return Number(value);
	}

	const text = String(value === null || value === undefined ? "" : value);
	const points = Array.from(text);

	return points.length === 0 ? 0 : points[0].codePointAt(0);
}

function go2jsCSVDelimText(value) {
	const code = go2jsCSVCodePoint(value);

	return code > 0 && code <= 0x10ffff ? String.fromCodePoint(code) : "";
}

function go2jsCSVValidDelim(value) {
	const code = go2jsCSVCodePoint(value);

	return Number.isInteger(code) && code !== 0 && code !== 34 && code !== 10 && code !== 13 && code !== 0xfffd && code <= 0x10ffff;
}

function go2jsCSVFindRune(text, code, from) {
	if (!Number.isInteger(code) || code < 0 || code > 0x10ffff) {
		return -1;
	}

	for (let index = from === undefined ? 0 : from; index < text.length;) {
		const found = text.codePointAt(index);

		if (found === code) {
			return index;
		}

		index += found > 0xffff ? 2 : 1;
	}

	return -1;
}

function go2jsCSVFirstRune(text) {
	if (text.length === 0) {
		return 0;
	}

	return text.codePointAt(0);
}

function go2jsCSVLineEndLen(text) {
	return typeof text === "string" && text.endsWith("\n") ? 1 : 0;
}

function go2jsCSVWithoutLineEnd(text) {
	return go2jsCSVLineEndLen(text) === 1 ? text.slice(0, -1) : text;
}

function go2jsCSVSpace(code) {
	return code === 0x20 || code === 0x09 || code === 0x0a || code === 0x0b || code === 0x0c || code === 0x0d ||
		code === 0x85 || code === 0xa0 || code === 0x1680 || (code >= 0x2000 && code <= 0x200a) ||
		code === 0x2028 || code === 0x2029 || code === 0x202f || code === 0x205f || code === 0x3000;
}

function go2jsCSVTrimLeadingSpace(text) {
	for (let index = 0; index < text.length;) {
		const code = text.codePointAt(index);

		if (!go2jsCSVSpace(code)) {
			return {text: text.slice(index), bytes: go2jsCSVByteLen(text.slice(0, index))};
		}

		index += code > 0xffff ? 2 : 1;
	}

	return {text: "", bytes: go2jsCSVByteLen(text)};
}

function go2jsCSVSource(source) {
	const rawText = go2jsRawText(go2jsUnwrap(source));
	const points = Array.from(rawText);
	let text = "";
	const offsets = [];
	let raw = 0;

	for (let index = 0; index < points.length; index++) {
		const point = points[index];

		if (point === "\r" && index + 1 < points.length && points[index + 1] === "\n") {
			text += "\n";
			offsets.push(raw);
			index++;
			raw += 2;
			continue;
		}

		text += point;
		offsets.push(raw);
		raw += go2jsCSVByteLen(point);
	}

	if (text.endsWith("\r") && points.length > 0 && points[points.length - 1] === "\r") {
		text = text.slice(0, -1);
		offsets.pop();
	}

	return {text: text, offsets: offsets, length: raw};
}

function go2jsCSVOffsetAt(source, index) {
	if (index <= 0) {
		return 0;
	}

	if (index >= source.offsets.length) {
		return source.length;
	}

	return source.offsets[index];
}

function go2jsCSVErrorBareQuote() {
	return go2jsSentinelError("bare \" in non-quoted-field")();
}

function go2jsCSVErrorQuote() {
	return go2jsSentinelError("extraneous or missing \" in quoted-field")();
}

function go2jsCSVErrorFieldCount() {
	return go2jsSentinelError("wrong number of fields")();
}

function go2jsCSVErrorTrailingComma() {
	return go2jsSentinelError("extra delimiter at end of line")();
}

function go2jsCSVInvalidDelimiter() {
	return go2jsNameError(go2jsSentinelError("csv: invalid field or comment delimiter")(), "*errors.errorString");
}

function go2jsCSVParseErrorZero() {
	const problem = new Error("");

	problem.__go2js_type = "*csv.ParseError";
	problem.__go2js_error_name = "*csv.ParseError";
	problem.StartLine = 0;
	problem.Line = 0;
	problem.Column = 0;
	problem.Err = null;
	problem.Error = function () {
		return go2jsCSVParseErrorMessage(this);
	};
	problem.Unwrap = function () {
		return this.Err === undefined ? null : this.Err;
	};

	return problem;
}

function go2jsCSVParseErrorMessage(problem) {
	const cause = problem.Err === undefined || problem.Err === null ? null : problem.Err;
	const start = Number(problem.StartLine === undefined ? 0 : problem.StartLine);
	const line = Number(problem.Line === undefined ? 0 : problem.Line);
	const column = Number(problem.Column === undefined ? 0 : problem.Column);
	const text = cause === null ? "" : go2jsErrorMessage(cause);

	if (cause === go2jsCSVErrorFieldCount()) {
		return "record on line " + String(line) + ": " + text;
	}

	if (start !== line) {
		return "record on line " + String(start) + "; parse error on line " + String(line) + ", column " + String(column) + ": " + text;
	}

	return "parse error on line " + String(line) + ", column " + String(column) + ": " + text;
}

function go2jsCSVNewParseError(startLine, line, column, err) {
	const problem = go2jsCSVParseErrorZero();

	problem.StartLine = startLine;
	problem.Line = line;
	problem.Column = column;
	problem.Err = err;
	problem.message = go2jsCSVParseErrorMessage(problem);
	problem.cause = err;

	return problem;
}

function go2jsCSVReaderTarget(reader) {
	if (reader !== null && reader !== undefined && reader.__go2js_pointer === true) {
		const value = reader[go2jsPointerGet]();

		return value === null || value === undefined ? reader : value;
	}

	return reader;
}

function go2jsCSVReadLine(reader) {
	const source = reader.source;

	if (reader.lineIndex >= source.text.length) {
		reader.lineIndex++;
		reader.numLine++;

		return {text: "", err: go2jsIOEOF()};
	}

	const start = reader.lineIndex;
	const endText = source.text.indexOf("\n", start);
	const end = endText === -1 ? source.text.length : endText + 1;
	const text = source.text.slice(start, end);

	reader.lineIndex = end;
	reader.numLine++;
	reader.offset = go2jsCSVOffsetAt(source, end);

	return {text: text, err: endText === -1 ? null : null};
}

function go2jsCSVReadRecord(reader, dst) {
	const r = go2jsCSVReaderTarget(reader);
	const comma = go2jsCSVCodePoint(r.Comma);
	const comment = go2jsCSVCodePoint(r.Comment);

	if (comment === comma || !go2jsCSVValidDelim(r.Comma) || (comment !== 0 && !go2jsCSVValidDelim(r.Comment))) {
		return [null, go2jsCSVInvalidDelimiter()];
	}

	let lineState = go2jsCSVReadLine(r);

	while (lineState.err === null || lineState.err === undefined) {
		if (comment !== 0 && go2jsCSVFirstRune(lineState.text) === comment) {
			lineState = go2jsCSVReadLine(r);
			continue;
		}

		if (go2jsCSVLineEndLen(lineState.text) === go2jsCSVByteLen(lineState.text)) {
			lineState = go2jsCSVReadLine(r);
			continue;
		}

		break;
	}

	if (lineState.err !== null && lineState.err !== undefined) {
		return [null, lineState.err];
	}

	let line = lineState.text;
	let errRead = lineState.err;
	const recLine = r.numLine;
	const pos = {line: r.numLine, col: 1};
	const fields = [];
	const positions = [];
	const commaText = go2jsCSVDelimText(r.Comma);
	const commaBytes = go2jsCSVByteLen(commaText);
	let err = null;

	parseField:
	for (;;) {
		if (r.TrimLeadingSpace === true) {
			const trimmed = go2jsCSVTrimLeadingSpace(line);

			if (trimmed.text === "") {
				pos.col -= go2jsCSVLineEndLen(line);
			}

			line = trimmed.text;
			pos.col += trimmed.bytes;
		}

		if (line.length === 0 || line[0] !== "\"") {
			const found = go2jsCSVFindRune(line, comma, 0);
			const field = found === -1 ? go2jsCSVWithoutLineEnd(line) : line.slice(0, found);

			if (r.LazyQuotes !== true) {
				const quote = field.indexOf("\"");

				if (quote !== -1) {
					err = go2jsCSVNewParseError(recLine, pos.line, pos.col + go2jsCSVByteLen(field.slice(0, quote)), go2jsCSVErrorBareQuote());
					break parseField;
				}
			}

			fields.push(go2jsCSVString(field));
			positions.push({line: pos.line, col: pos.col});

			if (found !== -1) {
				line = line.slice(found + (comma > 0xffff ? 2 : 1));
				pos.col += go2jsCSVByteLen(field) + commaBytes;
				continue parseField;
			}

			break parseField;
		}

		const fieldPos = {line: pos.line, col: pos.col};
		line = line.slice(1);
		pos.col += 1;
		let field = "";

		for (;;) {
			const quote = line.indexOf("\"");

			if (quote !== -1) {
				const prefix = line.slice(0, quote);

				field += prefix;
				line = line.slice(quote + 1);
				pos.col += go2jsCSVByteLen(prefix) + 1;
				const next = go2jsCSVFirstRune(line);

				if (next === 34) {
					field += "\"";
					line = line.slice(1);
					pos.col += 1;
					continue;
				}

				if (next === comma) {
					line = line.slice(comma > 0xffff ? 2 : 1);
					pos.col += commaBytes;
					fields.push(go2jsCSVString(field));
					positions.push(fieldPos);
					continue parseField;
				}

				if (go2jsCSVLineEndLen(line) === go2jsCSVByteLen(line)) {
					fields.push(go2jsCSVString(field));
					positions.push(fieldPos);
					break parseField;
				}

				if (r.LazyQuotes === true) {
					field += "\"";
					continue;
				}

				err = go2jsCSVNewParseError(recLine, pos.line, pos.col - 1, go2jsCSVErrorQuote());
				break parseField;
			}

			if (line.length > 0) {
				field += line;

				if (errRead !== null && errRead !== undefined) {
					break parseField;
				}

				pos.col += go2jsCSVByteLen(line);
				lineState = go2jsCSVReadLine(r);
				line = lineState.text;
				errRead = lineState.err;

				if (line.length > 0) {
					pos.line++;
					pos.col = 1;
				}

				if (errRead === go2jsIOEOF()) {
					errRead = null;
				}

				continue;
			}

			if (r.LazyQuotes !== true && (errRead === null || errRead === undefined)) {
				err = go2jsCSVNewParseError(recLine, pos.line, pos.col, go2jsCSVErrorQuote());
				break parseField;
			}

			fields.push(go2jsCSVString(field));
			positions.push(fieldPos);
			break parseField;
		}
	}

	if (err === null && errRead !== null && errRead !== undefined) {
		err = errRead;
	}

	const count = Number(r.FieldsPerRecord === null || r.FieldsPerRecord === undefined ? 0 : r.FieldsPerRecord);

	if (err === null) {
		if (count > 0 && fields.length !== count) {
			err = go2jsCSVNewParseError(recLine, recLine, 1, go2jsCSVErrorFieldCount());
		} else if (count === 0) {
			r.FieldsPerRecord = fields.length;
		}
	}

	r.fieldPositions = positions;

	const record = r.ReuseRecord === true && Array.isArray(r.lastRecord) ? r.lastRecord : [];

	record.length = 0;

	for (const field of fields) {
		record.push(field);
	}

	r.lastRecord = record;

	return [record, err];
}

function go2jsCSVReaderZero() {
	const reader = {
		__go2js_type: "*csv.Reader",
		source: go2jsCSVSource(""),
		lineIndex: 0,
		numLine: 0,
		offset: 0,
		Comma: 44,
		Comment: 0,
		FieldsPerRecord: 0,
		LazyQuotes: false,
		TrimLeadingSpace: false,
		ReuseRecord: false,
		TrailingComma: false,
		fieldPositions: [],
		lastRecord: null
	};

	reader.Read = function () {
		return go2jsCSVReadRecord(this, null);
	};
	reader.ReadAll = function () {
		const records = [];
		const target = go2jsCSVReaderTarget(this);

		for (;;) {
			const result = go2jsCSVReadRecord(target, null);

			if (result[1] === go2jsIOEOF()) {
				return [records, null];
			}

			if (result[1] !== null && result[1] !== undefined) {
				return [null, result[1]];
			}

			records.push(result[0]);
		}
	};
	reader.FieldPos = function (field) {
		const index = Number(field);
		const positions = go2jsCSVReaderTarget(this).fieldPositions;

		if (!Number.isInteger(index) || index < 0 || index >= positions.length) {
			go2jsPanic("out of range index passed to FieldPos");
		}

		const position = positions[index];

		return [position.line, position.col];
	};
	reader.InputOffset = function () {
		return go2jsCSVReaderTarget(this).offset;
	};
	reader.String = function () {
		return "";
	};

	let handle = reader;

	return go2jsPtr(
		() => handle,
		value => {
			handle = value;
		},
		"*csv.Reader",
	);
}

function go2jsCSVNewReader(source) {
	const reader = go2jsCSVReaderZero();
	const target = reader[go2jsPointerGet]();

	target.source = go2jsCSVSource(source);

	return reader;
}

function go2jsCSVReadAll(source) {
	const reader = go2jsCSVNewReader(source);
	const target = reader[go2jsPointerGet]();

	return target.ReadAll();
}

function go2jsCSVWriterTarget(writer) {
	if (writer !== null && writer !== undefined && writer.__go2js_pointer === true) {
		const value = writer[go2jsPointerGet]();

		return value === null || value === undefined ? writer : value;
	}

	return writer;
}

function go2jsCSVWriteText(writer, text) {
	if (writer.failed !== null && writer.failed !== undefined) {
		return writer.failed;
	}

	writer.pending += text;

	if (go2jsCSVByteLen(writer.pending) >= 4096) {
		go2jsCSVFlushWriter(writer);
	}

	return writer.failed === undefined ? null : writer.failed;
}

function go2jsCSVFlushWriter(writer) {
	if (writer.pending === "") {
		return null;
	}

	if (writer.failed !== null && writer.failed !== undefined) {
		return writer.failed;
	}

	const text = writer.pending;
	const target = go2jsUnwrap(writer.target);

	if (target === null || target === undefined) {
		return null;
	}

	let result = null;

	if (typeof target.WriteString === "function") {
		result = target.WriteString(text);
	} else if (typeof target.write === "function") {
		// the process's own stdout and stderr take text through a method of
		// their own, with no error to give back, so there is nothing to keep
		target.write(text);
	} else if (typeof target.Write === "function") {
		result = go2jsCallNow(target.Write, target, [go2jsStringToBytes(text)]);
	}

	if (Array.isArray(result) && result[1] !== null && result[1] !== undefined) {
		writer.failed = result[1];
	}

	if (writer.failed === null || writer.failed === undefined) {
		writer.pending = "";
	}

	return writer.failed === undefined ? null : writer.failed;
}

function go2jsCSVFieldNeedsQuotes(writer, field) {
	const text = String(field);

	if (text === "") {
		return false;
	}

	if (text === "\\.") {
		return true;
	}

	if (go2jsCSVFindRune(text, go2jsCSVCodePoint(writer.Comma), 0) !== -1 || text.indexOf("\"") !== -1 ||
		text.indexOf("\r") !== -1 || text.indexOf("\n") !== -1) {
		return true;
	}

	return go2jsCSVSpace(text.codePointAt(0));
}

function go2jsCSVWriteRecord(writer, record) {
	const target = go2jsCSVWriterTarget(writer);

	if (!go2jsCSVValidDelim(target.Comma)) {
		return go2jsCSVInvalidDelimiter();
	}

	const comma = go2jsCSVDelimText(target.Comma);
	const values = go2jsToArray(record);
	let line = "";

	for (let index = 0; index < values.length; index++) {
		if (index > 0) {
			line += comma;
		}

		const field = go2jsCSVString(values[index]);

		if (!go2jsCSVFieldNeedsQuotes(target, field)) {
			line += field;
			continue;
		}

		line += "\"";

		for (const point of Array.from(field)) {
			if (point === "\"") {
				line += "\"\"";
			} else if (point === "\r") {
				if (target.UseCRLF !== true) {
					line += "\r";
				}
			} else if (point === "\n") {
				line += target.UseCRLF === true ? "\r\n" : "\n";
			} else {
				line += point;
			}
		}

		line += "\"";
	}

	line += target.UseCRLF === true ? "\r\n" : "\n";

	return go2jsCSVWriteText(target, line);
}

function go2jsCSVWriterZero() {
	const writer = {
		__go2js_type: "*csv.Writer",
		target: null,
		pending: "",
		failed: null,
		Comma: 44,
		UseCRLF: false
	};

	writer.Write = function (record) {
		return go2jsCSVWriteRecord(this, record);
	};
	writer.WriteAll = function (records) {
		const target = go2jsCSVWriterTarget(this);

		for (const record of go2jsToArray(records)) {
			const failed = go2jsCSVWriteRecord(target, record);

			if (failed !== null && failed !== undefined) {
				return failed;
			}
		}

		return go2jsCSVFlushWriter(target);
	};
	writer.Flush = function () {
		return go2jsCSVFlushWriter(go2jsCSVWriterTarget(this));
	};
	writer.Error = function () {
		const target = go2jsCSVWriterTarget(this);

		return target.failed === undefined ? null : target.failed;
	};
	writer.String = function () {
		return go2jsCSVWriterTarget(this).pending;
	};

	let handle = writer;

	return go2jsPtr(
		() => handle,
		value => {
			handle = value;
		},
		"*csv.Writer",
	);
}

function go2jsCSVNewWriter(target) {
	const writer = go2jsCSVWriterZero();

	writer[go2jsPointerGet]().target = target;

	return writer;
}

function go2jsCSVWriteAll(target, records) {
	const writer = go2jsCSVNewWriter(target);

	return writer.WriteAll(records);
}
`
}
