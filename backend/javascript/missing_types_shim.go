package javascript

var tlsFuncs = map[string]string{
	"Config": "go2jsTLSConfig",
}

var httptraceFuncs = map[string]string{
	"ClientTrace":        "go2jsHTTPTraceClientTrace",
	"WithClientTrace":    "go2jsHTTPTraceWithClientTrace",
	"ContextClientTrace": "go2jsHTTPTraceContextClientTrace",
}

var embedFuncs = map[string]string{
	"FS": "go2jsEmbedFS",
}

var structsFuncs = map[string]string{
	"HostLayout": "go2jsStructsHostLayout",
}

func init() {
	mergeStdlibFuncs("crypto/tls", tlsFuncs)
	stdlibPkgAliases["crypto/tls"] = []string{"tls"}
	mergeStdlibFuncs("net/http/httptrace", httptraceFuncs)
	stdlibPkgAliases["net/http/httptrace"] = []string{"httptrace"}
	mergeStdlibFuncs("embed", embedFuncs)
	stdlibPkgAliases["embed"] = []string{"embed"}
	mergeStdlibFuncs("structs", structsFuncs)
	stdlibPkgAliases["structs"] = []string{"structs"}
}

func mergeStdlibFuncs(pkg string, funcs map[string]string) {
	if stdlibFuncMaps[pkg] == nil {
		stdlibFuncMaps[pkg] = map[string]string{}
	}
	for k, v := range funcs {
		stdlibFuncMaps[pkg][k] = v
	}
}

func missingTypesRuntimeSource() string {
	return `
function go2jsTLSConfig() { return { MinVersion: 0, MaxVersion: 0, ServerName: "", InsecureSkipVerify: false, Certificates: null, RootCAs: null, NextProtos: null, CipherSuites: null }; }
function Config() { return go2jsTLSConfig(); }
function go2jsHTTPTraceClientTrace() { return { GetConn: null, GotConn: null, PutIdleConn: null, GotFirstResponseByte: null, Got100Continue: null, Got1xxResponse: null, DNSStart: null, DNSDone: null, ConnectStart: null, ConnectDone: null, TLSHandshakeStart: null, TLSHandshakeDone: null, WroteHeaderField: null, WroteHeaders: null, Wait100Continue: null, WroteRequest: null }; }
function ClientTrace() { return go2jsHTTPTraceClientTrace(); }
function go2jsHTTPTraceWithClientTrace(ctx, trace) { return ctx; }
function go2jsHTTPTraceContextClientTrace(ctx) { return null; }
function go2jsEmbedFS() { return { __go2js_embed_fs: true, _files: {} }; }
function FS() { return go2jsEmbedFS(); }
function go2jsStructsHostLayout() { return {}; }
function HostLayout() { return go2jsStructsHostLayout(); }
`
}
