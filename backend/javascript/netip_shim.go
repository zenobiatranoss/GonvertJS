package javascript

var netipFuncs = map[string]string{
	"AddrFrom4":               "go2jsNetipAddrFrom4",
	"AddrFrom16":              "go2jsNetipAddrFrom16",
	"AddrFromSlice":           "go2jsNetipAddrFromSlice",
	"AddrPortFrom":            "go2jsNetipAddrPortFrom",
	"IPv4Unspecified":         "go2jsNetipIPv4Unspecified",
	"IPv6LinkLocalAllNodes":   "go2jsNetipIPv6LinkLocalAllNodes",
	"IPv6LinkLocalAllRouters": "go2jsNetipIPv6LinkLocalAllRouters",
	"IPv6Loopback":            "go2jsNetipIPv6Loopback",
	"IPv6Unspecified":         "go2jsNetipIPv6Unspecified",
	"MustParseAddr":           "go2jsNetipMustParseAddr",
	"MustParseAddrPort":       "go2jsNetipMustParseAddrPort",
	"MustParsePrefix":         "go2jsNetipMustParsePrefix",
	"ParseAddr":               "go2jsNetipParseAddr",
	"ParseAddrPort":           "go2jsNetipParseAddrPort",
	"ParsePrefix":             "go2jsNetipParsePrefix",
	"PrefixFrom":              "go2jsNetipPrefixFrom",
}

var netipTypes = map[string]string{
	"Addr":     "go2jsNetipAddrZero",
	"AddrPort": "go2jsNetipAddrPortZero",
	"Prefix":   "go2jsNetipPrefixZero",
}

func netipRuntimeSource() string {
	return `
function go2jsNetipIsIPv4Bytes(b) {
	return b.length === 4;
}
function go2jsNetipCloneBytes(b) {
	if (b instanceof Uint8Array) return new Uint8Array(b);
	if (Array.isArray(b)) return Uint8Array.from(b);
	return new Uint8Array(0);
}
function go2jsNetipBytesToAddrBytes16(b) {
	b = go2jsNetipCloneBytes(b);
	if (b.length === 4) {
		let out = new Uint8Array(16);
		out[10]=0xff; out[11]=0xff;
		out[12]=b[0]; out[13]=b[1]; out[14]=b[2]; out[15]=b[3];
		return {bytes: out, is4: true, zone: ""};
	}
	if (b.length === 16) {
		// check v4-mapped
		let v4 = true;
		for (let i=0;i<10;i++){ if (b[i]!==0) { v4=false; break; } }
		if (v4 && b[10]===0xff && b[11]===0xff) return {bytes: b, is4: true, zone: ""};
		return {bytes: b, is4: false, zone: ""};
	}
	return null;
}
function go2jsNetipAddrFromParts(bytes16, is4, zone) {
	let a = Object.create(null);
	a.__go2js_netip = "addr";
	a._b = bytes16; // 16 bytes
	a._is4 = !!is4;
	a._zone = zone || "";
	a._valid = true;
	return a;
}
function go2jsNetipAddrInvalid() {
	let a = Object.create(null);
	a.__go2js_netip = "addr";
	a._b = new Uint8Array(16);
	a._is4 = false;
	a._zone = "";
	a._valid = false;
	return a;
}
function go2jsNetipAddrIsValid(a) { return !!(a && a._valid); }
function go2jsNetipAddrIs4(a) { return go2jsNetipAddrIsValid(a) && a._is4; }
function go2jsNetipAddrIs6(a) { return go2jsNetipAddrIsValid(a) && !a._is4; }
function go2jsNetipAddrIs4In6(a) {
	if (!go2jsNetipAddrIsValid(a) || a._is4) return false;
	let b=a._b;
	for(let i=0;i<10;i++) if(b[i]!==0) return false;
	return b[10]===0xff && b[11]===0xff;
}
function go2jsNetipAddrBitLen(a) {
	if (!go2jsNetipAddrIsValid(a)) return 0;
	return a._is4 ? 32 : 128;
}
function go2jsNetipAddrZone(a) { return (go2jsNetipAddrIsValid(a) && !a._is4) ? (a._zone||"") : ""; }
function go2jsNetipAddrBytes4(a) {
	return [a._b[12],a._b[13],a._b[14],a._b[15]];
}
function go2jsNetipAddrBytes16(a) {
	let out=[]; for(let i=0;i<16;i++) out.push(a._b[i]); return out;
}
function go2jsNetipAddrString(a) {
	if (!go2jsNetipAddrIsValid(a)) return "invalid IP";
	if (a._is4) {
		return a._b[12]+"."+a._b[13]+"."+a._b[14]+"."+a._b[15];
	}
	// IPv6 canonical
	let parts=[];
	for(let i=0;i<8;i++) parts.push(((a._b[i*2]<<8)|a._b[i*2+1]).toString(16));
	// find longest zero run
	let bestS=-1,bestL=0,curS=-1,curL=0;
	for(let i=0;i<8;i++){
		if(parts[i]==="0"){ if(curS<0){curS=i;curL=1;} else curL++; }
		else { if(curL>bestL){bestS=curS;bestL=curL;} curS=-1;curL=0; }
	}
	if(curL>bestL){bestS=curS;bestL=curL;}
	let s="";
	if(bestL>1){
		let left=parts.slice(0,bestS).join(":");
		let right=parts.slice(bestS+bestL).join(":");
		if(bestS===0 && bestS+bestL===8) s="::";
		else if(bestS===0) s="::"+right;
		else if(bestS+bestL===8) s=left+"::";
		else s=left+"::"+right;
	} else s=parts.join(":");
	if(a._zone) s += "%" + a._zone;
	return s;
}
function go2jsNetipAddrCompare(a,b) {
	let aa = go2jsNetipAddrString(a), bb = go2jsNetipAddrString(b);
	// proper compare: invalid < v4 < v6, then bytes, then zone
	function cls(x){ if(!go2jsNetipAddrIsValid(x)) return 0; return x._is4?1:2; }
	let ca=cls(a), cb=cls(b);
	if(ca!==cb) return ca<cb?-1:1;
	if(ca===0) return 0;
	for(let i=0;i<16;i++){ if(a._b[i]!==b._b[i]) return a._b[i]<b._b[i]?-1:1; }
	let za=a._zone||"", zb=b._zone||"";
	if(za===zb) return 0;
	return za<zb?-1:1;
}
function go2jsNetipAddrEqual(a,b) { return go2jsNetipAddrCompare(a,b)===0; }
function go2jsNetipAddrIsUnspecified(a){ if(!go2jsNetipAddrIsValid(a)) return false; for(let i=0;i<16;i++){ let expect=(a._is4 && i>=10 && i<=11)?0xff:0; if(a._b[i]!==expect) return false; } return true; }
function go2jsNetipAddrIsLoopback(a){
	if(!go2jsNetipAddrIsValid(a)) return false;
	if(a._is4) return a._b[12]===127;
	for(let i=0;i<15;i++) if(a._b[i]!==0) return false;
	return a._b[15]===1;
}
function go2jsNetipAddrIsMulticast(a){
	if(!go2jsNetipAddrIsValid(a)) return false;
	if(a._is4) return (a._b[12]&0xf0)===0xe0;
	return a._b[0]===0xff;
}
function go2jsNetipAddrIsInterfaceLocalMulticast(a){ return go2jsNetipAddrIsValid(a) && !a._is4 && a._b[0]===0xff && (a._b[1]&0x0f)===0x01; }
function go2jsNetipAddrIsLinkLocalMulticast(a){ if(!go2jsNetipAddrIsValid(a)) return false; if(a._is4) return a._b[12]===224 && a._b[13]===0 && a._b[14]===0; return a._b[0]===0xff && (a._b[1]&0x0f)===0x02; }
function go2jsNetipAddrIsLinkLocalUnicast(a){ if(!go2jsNetipAddrIsValid(a)) return false; if(a._is4) return a._b[12]===169 && a._b[13]===254; return a._b[0]===0xfe && (a._b[1]&0xc0)===0x80; }
function go2jsNetipAddrIsGlobalUnicast(a){
	if(!go2jsNetipAddrIsValid(a)) return false;
	if(go2jsNetipAddrIsUnspecified(a)||go2jsNetipAddrIsLoopback(a)||go2jsNetipAddrIsMulticast(a)||go2jsNetipAddrIsLinkLocalUnicast(a)) return false;
	if(a._is4) return true;
	// IPv6: not fc00::/7 unique local is global-ish here (simplified)
	return !((a._b[0]&0xfe)===0xfc);
}
function go2jsNetipAddrIsPrivate(a){
	if(!go2jsNetipAddrIsValid(a)) return false;
	if(a._is4){
		return a._b[12]===10 || (a._b[12]===172 && (a._b[13]&0xf0)===16) || (a._b[12]===192 && a._b[13]===168);
	}
	return (a._b[0]&0xfe)===0xfc;
}
function go2jsNetipAddrAs4(a){ if(!go2jsNetipAddrIs4(a)) return [0,0,0,0]; return go2jsNetipAddrBytes4(a); }
function go2jsNetipAddrAs16(a){ if(!go2jsNetipAddrIsValid(a)) return new Array(16).fill(0); return go2jsNetipAddrBytes16(a); }
function go2jsNetipAddrAsSlice(a){
	if(!go2jsNetipAddrIsValid(a)) return null;
	if(a._is4) return go2jsSliceTyped("[]uint8", go2jsNetipAddrBytes4(a));
	return go2jsSliceTyped("[]uint8", go2jsNetipAddrBytes16(a));
}
function go2jsNetipAddrNext(a){
	if(!go2jsNetipAddrIsValid(a)) return a;
	let b=new Uint8Array(a._b);
	for(let i=15;i>=0;i--){ b[i]=(b[i]+1)&0xff; if(b[i]!==0) break; if(i===0) return go2jsNetipAddrInvalid(); }
	return go2jsNetipAddrFromParts(b,a._is4,a._zone);
}
function go2jsNetipAddrPrev(a){
	if(!go2jsNetipAddrIsValid(a)) return a;
	let b=new Uint8Array(a._b);
	for(let i=15;i>=0;i--){ if(b[i]>0){ b[i]--; break; } b[i]=0xff; if(i===0) return go2jsNetipAddrInvalid(); }
	// check didn't wrap to invalid for v4
	return go2jsNetipAddrFromParts(b,a._is4,a._zone);
}
function go2jsNetipAddrWithZone(a,zone){
	if(!go2jsNetipAddrIsValid(a)) return a;
	if(a._is4) { if(!zone) return a; zone=""; }
	return go2jsNetipAddrFromParts(new Uint8Array(a._b), a._is4, zone||"");
}
function go2jsNetipAddrUnmap(a){ if(go2jsNetipAddrIs4In6(a)) return go2jsNetipAddrFromParts(new Uint8Array(a._b), true, ""); return a; }
function go2jsNetipAddrMarshalText(a){ return [go2jsStringToBytes(go2jsNetipAddrString(a)), null]; }
function go2jsNetipAddrMarshalBinary(a){ return [go2jsStringToBytes(go2jsNetipAddrString(a)), null]; }
function go2jsNetipAddrAppendTo(a,b){
	let s=go2jsStringToBytes(go2jsNetipAddrString(a));
	let dst=go2jsToArray(b||[]);
	for(let i=0;i<s.length;i++) dst.push(s[i]);
	return go2jsSliceTyped("[]uint8", dst);
}
`
}
func netipRuntimeSource2() string {
	return `
function go2jsNetipParseIPv4(s) {
	let parts = s.split(".");
	if (parts.length !== 4) return null;
	let b = new Uint8Array(4);
	for (let i=0;i<4;i++) {
		let p = parts[i];
		if (p.length === 0 || p.length > 3) return null;
		if (p.length > 1 && p[0] === "0") return null;
		for (let j=0;j<p.length;j++) { let c=p.charCodeAt(j); if(c<48||c>57) return null; }
		let n = Number(p);
		if (n<0 || n>255) return null;
		b[i]=n;
	}
	return b;
}
function go2jsNetipParseIPv6(s) {
	let zone = "";
	let pct = s.indexOf("%");
	if (pct >= 0) { zone = s.slice(pct+1); s = s.slice(0,pct); if(zone==="") return null; }
	if (s === "" ) return null;
	let halves = s.split("::");
	if (halves.length > 2) return null;
	function parseSide(side, allowV4) {
		if (side === "") return [];
		let parts = side.split(":");
		let out = [];
		for (let i=0;i<parts.length;i++) {
			let p = parts[i];
			if (p === "") return null;
			if (p.indexOf(".") >= 0) {
				if (!allowV4 || i !== parts.length-1) return null;
				let v4 = go2jsNetipParseIPv4(p);
				if (!v4) return null;
				out.push((v4[0]<<8)|v4[1]);
				out.push((v4[2]<<8)|v4[3]);
				continue;
			}
			if (p.length > 4) return null;
			let n = 0;
			for (let j=0;j<p.length;j++) {
				let c=p.charCodeAt(j), v;
				if(c>=48&&c<=57) v=c-48;
				else if(c>=65&&c<=70) v=c-55;
				else if(c>=97&&c<=102) v=c-87;
				else return null;
				n = (n<<4)|v;
			}
			out.push(n);
		}
		return out;
	}
	let left = parseSide(halves[0], halves.length===1);
	if (left === null) return null;
	let right = halves.length===2 ? parseSide(halves[1], true) : [];
	if (right === null) return null;
	let full;
	if (halves.length===2) {
		let fill = 8 - left.length - right.length;
		if (fill < 0) return null;
		full = left.concat(new Array(fill).fill(0)).concat(right);
	} else {
		if (left.length !== 8) return null;
		full = left;
	}
	if (full.length !== 8) return null;
	let b = new Uint8Array(16);
	for (let i=0;i<8;i++){ b[i*2]=(full[i]>>8)&0xff; b[i*2+1]=full[i]&0xff; }
	let is4mapped = true;
	for(let i=0;i<10;i++){ if(b[i]!==0){is4mapped=false;break;} }
	if(is4mapped && b[10]===0xff && b[11]===0xff && zone==="") return {bytes:b,is4:true,zone:""};
	return {bytes:b,is4:false,zone:zone};
}
function go2jsNetipParseAddrInternal(s) {
	if (typeof s !== "string") s = String(s);
	if (s === "") return {addr: go2jsNetipAddrInvalid(), err: go2jsError("unable to parse IP")};
	if (s.indexOf(":") >= 0) {
		let r = go2jsNetipParseIPv6(s);
		if (!r) return {addr: go2jsNetipAddrInvalid(), err: go2jsError("unable to parse IP " + s)};
		return {addr: go2jsNetipAddrFromParts(r.bytes,r.is4,r.zone), err: null};
	}
	let v4 = go2jsNetipParseIPv4(s);
	if (!v4) return {addr: go2jsNetipAddrInvalid(), err: go2jsError("unable to parse IP " + s)};
	let b = new Uint8Array(16);
	b[10]=0xff; b[11]=0xff; b[12]=v4[0]; b[13]=v4[1]; b[14]=v4[2]; b[15]=v4[3];
	return {addr: go2jsNetipAddrFromParts(b,true,""), err: null};
}
function go2jsNetipParseAddr(s) {
	let r = go2jsNetipParseAddrInternal(String(s));
	return [r.addr, r.err];
}
function go2jsNetipMustParseAddr(s) {
	let r = go2jsNetipParseAddrInternal(String(s));
	if (r.err) throw go2jsRuntimePanic("netip.MustParseAddr: " + r.err.message);
	return r.addr;
}
function go2jsNetipAddrFrom4(a) {
	let arr = Array.isArray(a) ? a : go2jsToArray(a);
	let b = new Uint8Array(16);
	b[10]=0xff; b[11]=0xff;
	b[12]=arr[0]&0xff; b[13]=arr[1]&0xff; b[14]=arr[2]&0xff; b[15]=arr[3]&0xff;
	return go2jsNetipAddrFromParts(b,true,"");
}
function go2jsNetipAddrFrom16(a) {
	let arr = Array.isArray(a) ? a : go2jsToArray(a);
	let b = new Uint8Array(16);
	for(let i=0;i<16;i++) b[i]=arr[i]&0xff;
	let is4=true;
	for(let i=0;i<10;i++){ if(b[i]!==0){is4=false;break;} }
	if(is4 && b[10]===0xff && b[11]===0xff) return go2jsNetipAddrFromParts(b,true,"");
	return go2jsNetipAddrFromParts(b,false,"");
}
function go2jsNetipAddrFromSlice(s) {
	if (s === null || s === undefined) return [go2jsNetipAddrInvalid(), false];
	let arr = go2jsToArray(s);
	if (arr.length === 4) {
		let b = new Uint8Array(16); b[10]=0xff;b[11]=0xff;
		for(let i=0;i<4;i++) b[12+i]=arr[i]&0xff;
		return [go2jsNetipAddrFromParts(b,true,""), true];
	}
	if (arr.length === 16) {
		let b=new Uint8Array(16); for(let i=0;i<16;i++) b[i]=arr[i]&0xff;
		let is4=true; for(let i=0;i<10;i++){if(b[i]!==0){is4=false;break;}}
		if(is4&&b[10]===0xff&&b[11]===0xff) return [go2jsNetipAddrFromParts(b,true,""), true];
		return [go2jsNetipAddrFromParts(b,false,""), true];
	}
	return [go2jsNetipAddrInvalid(), false];
}
function go2jsNetipIPv4Unspecified() { return go2jsNetipAddrFrom4([0,0,0,0]); }
function go2jsNetipIPv6Unspecified() { return go2jsNetipAddrFrom16(new Array(16).fill(0)); }
function go2jsNetipIPv6Loopback() { let b=new Array(16).fill(0); b[15]=1; return go2jsNetipAddrFrom16(b); }
function go2jsNetipIPv6LinkLocalAllNodes() { let b=new Array(16).fill(0); b[0]=0xff;b[1]=0x02;b[15]=1; return go2jsNetipAddrFrom16(b); }
function go2jsNetipIPv6LinkLocalAllRouters() { let b=new Array(16).fill(0); b[0]=0xff;b[1]=0x02;b[15]=2; return go2jsNetipAddrFrom16(b); }
`
}
func netipRuntimeSource3() string {
	return `
function go2jsNetipAddrPortFrom(addr, port) {
	return {__go2js_netip:"addrport", _addr: addr, _port: Number(port)&0xffff, _valid: go2jsNetipAddrIsValid(addr)};
}
function go2jsNetipAddrPortZero() { return {__go2js_netip:"addrport", _addr: go2jsNetipAddrInvalid(), _port:0, _valid:false}; }
function go2jsNetipAddrPortAddr(ap){ return ap && ap._addr ? ap._addr : go2jsNetipAddrInvalid(); }
function go2jsNetipAddrPortPort(ap){ return ap ? (ap._port&0xffff) : 0; }
function go2jsNetipAddrPortIsValid(ap){ return !!(ap && ap._valid && go2jsNetipAddrIsValid(ap._addr)); }
function go2jsNetipAddrPortString(ap){
	if(!go2jsNetipAddrPortIsValid(ap)) return "invalid AddrPort";
	let a=go2jsNetipAddrPortAddr(ap);
	let as=go2jsNetipAddrString(a);
	if(go2jsNetipAddrIs6(a)) return "["+as+"]:"+go2jsNetipAddrPortPort(ap);
	return as+":"+go2jsNetipAddrPortPort(ap);
}
function go2jsNetipAddrPortCompare(a,b){
	let c=go2jsNetipAddrCompare(go2jsNetipAddrPortAddr(a), go2jsNetipAddrPortAddr(b));
	if(c!==0) return c;
	let pa=go2jsNetipAddrPortPort(a), pb=go2jsNetipAddrPortPort(b);
	return pa===pb?0:(pa<pb?-1:1);
}
function go2jsNetipAddrPortMarshalText(ap){ return [go2jsStringToBytes(go2jsNetipAddrPortString(ap)), null]; }
function go2jsNetipAddrPortMarshalBinary(ap){ return go2jsNetipAddrPortMarshalText(ap); }
function go2jsNetipAddrPortAppendTo(ap,b){ let s=go2jsStringToBytes(go2jsNetipAddrPortString(ap)); let dst=go2jsToArray(b||[]); for(let i=0;i<s.length;i++) dst.push(s[i]); return go2jsSliceTyped("[]uint8", dst); }
function go2jsNetipParseAddrPort(s){
	s=String(s);
	let col = s.lastIndexOf(":");
	if(col < 0) return [go2jsNetipAddrPortZero(), go2jsError("invalid AddrPort "+s)];
	let host=s.slice(0,col), portStr=s.slice(col+1);
	if(host.length===0) return [go2jsNetipAddrPortZero(), go2jsError("invalid AddrPort "+s)];
	if(host[0]==="["){
		if(host[host.length-1]!=="]") return [go2jsNetipAddrPortZero(), go2jsError("invalid AddrPort "+s)];
		host=host.slice(1,-1);
	}
	if(portStr.length===0) return [go2jsNetipAddrPortZero(), go2jsError("invalid AddrPort "+s)];
	for(let i=0;i<portStr.length;i++){ let c=portStr.charCodeAt(i); if(c<48||c>57) return [go2jsNetipAddrPortZero(), go2jsError("invalid AddrPort "+s)]; }
	let port=Number(portStr);
	if(port<0||port>65535) return [go2jsNetipAddrPortZero(), go2jsError("invalid AddrPort "+s)];
	let r=go2jsNetipParseAddrInternal(host);
	if(r.err) return [go2jsNetipAddrPortZero(), r.err];
	return [go2jsNetipAddrPortFrom(r.addr, port), null];
}
function go2jsNetipMustParseAddrPort(s){ let r=go2jsNetipParseAddrPort(s); if(r[1]) throw go2jsRuntimePanic("netip.MustParseAddrPort: "+r[1].message); return r[0]; }

function go2jsNetipPrefixFrom(addr, bits) {
	bits = Number(bits);
	let valid = go2jsNetipAddrIsValid(addr) && bits >= 0 && bits <= go2jsNetipAddrBitLen(addr);
	return {__go2js_netip:"prefix", _addr: addr, _bits: bits, _valid: valid};
}
function go2jsNetipPrefixZero(){ return {__go2js_netip:"prefix", _addr: go2jsNetipAddrInvalid(), _bits:0, _valid:false}; }
function go2jsNetipPrefixAddr(p){ return p && p._addr ? p._addr : go2jsNetipAddrInvalid(); }
function go2jsNetipPrefixBits(p){ return p ? Number(p._bits) : 0; }
function go2jsNetipPrefixIsValid(p){ return !!(p && p._valid && go2jsNetipAddrIsValid(p._addr)); }
function go2jsNetipPrefixString(p){ if(!go2jsNetipPrefixIsValid(p)) return "invalid Prefix"; return go2jsNetipAddrString(p._addr)+"/"+p._bits; }
function go2jsNetipPrefixMasked(p){
	if(!go2jsNetipPrefixIsValid(p)) return p;
	let a=p._addr; let bits=p._bits;
	let b=new Uint8Array(a._b);
	for(let i=0;i<16;i++){
		let bitStart=i*8;
		for(let j=0;j<8;j++){
			let bit=bitStart+j;
			if(a._is4 && bit < 96) continue;
			let rel = a._is4 ? bit-96 : bit;
			let max = a._is4 ? 32 : 128;
			if(rel >= bits && rel < max) b[i] &= ~(1<<(7-j));
		}
	}
	return go2jsNetipPrefixFrom(go2jsNetipAddrFromParts(b,a._is4,a._zone), bits);
}
function go2jsNetipPrefixContains(p, addr){
	if(!go2jsNetipPrefixIsValid(p) || !go2jsNetipAddrIsValid(addr)) return false;
	let a=p._addr;
	if(a._is4 !== addr._is4) return false;
	let bits=p._bits;
	for(let i=0;i<16;i++){
		for(let j=0;j<8;j++){
			let bit=a._is4 ? (i*8+j-96) : (i*8+j);
			let max=a._is4?32:128;
			if(a._is4 && (i*8+j) < 96) continue;
			if(bit>=bits) return true;
			let mask=1<<(7-j);
			if((a._b[i]&mask)!==(addr._b[i]&mask)) return false;
		}
	}
	return true;
}
function go2jsNetipPrefixOverlaps(p,o){
	if(!go2jsNetipPrefixIsValid(p)||!go2jsNetipPrefixIsValid(o)) return false;
	if(p._addr._is4!==o._addr._is4) return false;
	let bits=Math.min(p._bits,o._bits);
	let a=p._addr,b=o._addr;
	for(let i=0;i<16;i++){
		for(let j=0;j<8;j++){
			let bit=a._is4 ? (i*8+j-96) : (i*8+j);
			if(a._is4 && (i*8+j) < 96) continue;
			if(bit>=bits) return true;
			let mask=1<<(7-j);
			if((a._b[i]&mask)!==(b._b[i]&mask)) return false;
		}
	}
	return true;
}
function go2jsNetipParsePrefix(s){
	s=String(s);
	let slash=s.lastIndexOf("/");
	if(slash<0) return [go2jsNetipPrefixZero(), go2jsError("invalid prefix "+s)];
	let addrS=s.slice(0,slash), bitsS=s.slice(slash+1);
	let r=go2jsNetipParseAddrInternal(addrS);
	if(r.err) return [go2jsNetipPrefixZero(), r.err];
	if(bitsS.length===0) return [go2jsNetipPrefixZero(), go2jsError("invalid prefix "+s)];
	for(let i=0;i<bitsS.length;i++){ let c=bitsS.charCodeAt(i); if(c<48||c>57) return [go2jsNetipPrefixZero(), go2jsError("invalid prefix "+s)]; }
	let bits=Number(bitsS);
	let max=r.addr._is4?32:128;
	if(bits<0||bits>max) return [go2jsNetipPrefixZero(), go2jsError("invalid prefix "+s)];
	return [go2jsNetipPrefixFrom(r.addr,bits), null];
}
function go2jsNetipMustParsePrefix(s){ let r=go2jsNetipParsePrefix(s); if(r[1]) throw go2jsRuntimePanic("netip.MustParsePrefix: "+r[1].message); return r[0]; }
function go2jsNetipPrefixMarshalText(p){ return [go2jsStringToBytes(go2jsNetipPrefixString(p)), null]; }
function go2jsNetipPrefixMarshalBinary(p){ return go2jsNetipPrefixMarshalText(p); }
function go2jsNetipPrefixAppendTo(p,b){ let s=go2jsStringToBytes(go2jsNetipPrefixString(p)); let dst=go2jsToArray(b||[]); for(let i=0;i<s.length;i++) dst.push(s[i]); return go2jsSliceTyped("[]uint8", dst); }
`
}
func netipRuntimeSource4() string {
	return `
function go2jsNetipAddrUnmarshalText(a, text) {
	let s = typeof text === "string" ? text : go2jsBytesToString(text);
	let r = go2jsNetipParseAddrInternal(s);
	if (r.err) return r.err;
	a._b = r.addr._b; a._is4 = r.addr._is4; a._zone = r.addr._zone; a._valid = r.addr._valid;
	return null;
}
function go2jsNetipAddrUnmarshalBinary(a, b) { return go2jsNetipAddrUnmarshalText(a, b); }
function go2jsNetipAddrPortUnmarshalText(ap, text) {
	let s = typeof text === "string" ? text : go2jsBytesToString(text);
	let r = go2jsNetipParseAddrPort(s);
	if (r[1]) return r[1];
	ap._addr=r[0]._addr; ap._port=r[0]._port; ap._valid=r[0]._valid;
	return null;
}
function go2jsNetipAddrPortUnmarshalBinary(ap,b){ return go2jsNetipAddrPortUnmarshalText(ap,b); }
function go2jsNetipPrefixUnmarshalText(p, text) {
	let s = typeof text === "string" ? text : go2jsBytesToString(text);
	let r = go2jsNetipParsePrefix(s);
	if (r[1]) return r[1];
	p._addr=r[0]._addr; p._bits=r[0]._bits; p._valid=r[0]._valid;
	return null;
}
function go2jsNetipPrefixUnmarshalBinary(p,b){ return go2jsNetipPrefixUnmarshalText(p,b); }
function go2jsNetipAddrFrom(a){ return a; }
function go2jsNetipAddrZero() { return go2jsNetipAddrInvalid(); }
function go2jsNetipAddrIs6Method(a){ return go2jsNetipAddrIs6(a); }
function go2jsNetipAddrIs4Method(a){ return go2jsNetipAddrIs4(a); }
function go2jsNetipAddrStringMethod(a){ return go2jsNetipAddrString(a); }
function go2jsNetipAddrIsValidMethod(a){ return go2jsNetipAddrIsValid(a); }
function go2jsNetipAddrLess(a,b){ return go2jsNetipAddrCompare(a,b) < 0; }
function go2jsNetipAddrPortLess(a,b){ return go2jsNetipAddrPortCompare(a,b) < 0; }
function go2jsNetipPrefixIsSingleIP(p){ if(!go2jsNetipPrefixIsValid(p)) return false; return p._bits === go2jsNetipAddrBitLen(p._addr); }
function go2jsNetipAddrAppendBinary(a,b){ return go2jsNetipAddrAppendTo(a,b); }
function go2jsNetipAddrPortAppendBinary(ap,b){ return go2jsNetipAddrPortAppendTo(ap,b); }
function go2jsNetipPrefixAppendBinary(p,b){ return go2jsNetipPrefixAppendTo(p,b); }
`
}

func init() {
	stdlibFuncMaps["net/netip"] = netipFuncs
	stdlibPkgAliases["net/netip"] = []string{"netip"}
	supportedStdlibPackages["net/netip"] = funcSet(netipFuncs)
	supportedStdlibPackages["netip"] = funcSet(netipFuncs)

	for name, ctor := range netipTypes {
		packageTypes["net/netip."+name] = ctor
		packageTypes["netip."+name] = ctor
	}

	// Methods on named netip types.
	for k, v := range map[string]string{
		"net/netip.Addr.IsValid":                   "go2jsNetipAddrIsValid",
		"net/netip.Addr.String":                    "go2jsNetipAddrString",
		"net/netip.Addr.Is4":                       "go2jsNetipAddrIs4",
		"net/netip.Addr.Is6":                       "go2jsNetipAddrIs6",
		"net/netip.Addr.Is4In6":                    "go2jsNetipAddrIs4In6",
		"net/netip.Addr.IsLoopback":                "go2jsNetipAddrIsLoopback",
		"net/netip.Addr.IsMulticast":               "go2jsNetipAddrIsMulticast",
		"net/netip.Addr.IsInterfaceLocalMulticast": "go2jsNetipAddrIsInterfaceLocalMulticast",
		"net/netip.Addr.IsLinkLocalMulticast":      "go2jsNetipAddrIsLinkLocalMulticast",
		"net/netip.Addr.IsLinkLocalUnicast":        "go2jsNetipAddrIsLinkLocalUnicast",
		"net/netip.Addr.IsGlobalUnicast":           "go2jsNetipAddrIsGlobalUnicast",
		"net/netip.Addr.IsPrivate":                 "go2jsNetipAddrIsPrivate",
		"net/netip.Addr.IsUnspecified":             "go2jsNetipAddrIsUnspecified",
		"net/netip.Addr.BitLen":                    "go2jsNetipAddrBitLen",
		"net/netip.Addr.Zone":                      "go2jsNetipAddrZone",
		"net/netip.Addr.WithZone":                  "go2jsNetipAddrWithZone",
		"net/netip.Addr.Unmap":                     "go2jsNetipAddrUnmap",
		"net/netip.Addr.Compare":                   "go2jsNetipAddrCompare",
		"net/netip.Addr.Less":                      "go2jsNetipAddrLess",
		"net/netip.Addr.Next":                      "go2jsNetipAddrNext",
		"net/netip.Addr.Prev":                      "go2jsNetipAddrPrev",
		"net/netip.Addr.As4":                       "go2jsNetipAddrAs4",
		"net/netip.Addr.As16":                      "go2jsNetipAddrAs16",
		"net/netip.Addr.AsSlice":                   "go2jsNetipAddrAsSlice",
		"net/netip.Addr.MarshalText":               "go2jsNetipAddrMarshalText",
		"net/netip.Addr.MarshalBinary":             "go2jsNetipAddrMarshalBinary",
		"net/netip.Addr.UnmarshalText":             "go2jsNetipAddrUnmarshalText",
		"net/netip.Addr.UnmarshalBinary":           "go2jsNetipAddrUnmarshalBinary",
		"net/netip.Addr.AppendTo":                  "go2jsNetipAddrAppendTo",
		"net/netip.Addr.AppendBinary":              "go2jsNetipAddrAppendBinary",
		"net/netip.AddrPort.Addr":                  "go2jsNetipAddrPortAddr",
		"net/netip.AddrPort.Port":                  "go2jsNetipAddrPortPort",
		"net/netip.AddrPort.IsValid":               "go2jsNetipAddrPortIsValid",
		"net/netip.AddrPort.String":                "go2jsNetipAddrPortString",
		"net/netip.AddrPort.Compare":               "go2jsNetipAddrPortCompare",
		"net/netip.AddrPort.MarshalText":           "go2jsNetipAddrPortMarshalText",
		"net/netip.AddrPort.MarshalBinary":         "go2jsNetipAddrPortMarshalBinary",
		"net/netip.AddrPort.UnmarshalText":         "go2jsNetipAddrPortUnmarshalText",
		"net/netip.AddrPort.UnmarshalBinary":       "go2jsNetipAddrPortUnmarshalBinary",
		"net/netip.AddrPort.AppendTo":              "go2jsNetipAddrPortAppendTo",
		"net/netip.AddrPort.AppendBinary":          "go2jsNetipAddrPortAppendBinary",
		"net/netip.AddrPort.Less":                  "go2jsNetipAddrPortLess",
		"net/netip.Prefix.Addr":                    "go2jsNetipPrefixAddr",
		"net/netip.Prefix.Bits":                    "go2jsNetipPrefixBits",
		"net/netip.Prefix.IsValid":                 "go2jsNetipPrefixIsValid",
		"net/netip.Prefix.String":                  "go2jsNetipPrefixString",
		"net/netip.Prefix.Masked":                  "go2jsNetipPrefixMasked",
		"net/netip.Prefix.Contains":                "go2jsNetipPrefixContains",
		"net/netip.Prefix.Overlaps":                "go2jsNetipPrefixOverlaps",
		"net/netip.Prefix.MarshalText":             "go2jsNetipPrefixMarshalText",
		"net/netip.Prefix.MarshalBinary":           "go2jsNetipPrefixMarshalBinary",
		"net/netip.Prefix.UnmarshalText":           "go2jsNetipPrefixUnmarshalText",
		"net/netip.Prefix.UnmarshalBinary":         "go2jsNetipPrefixUnmarshalBinary",
		"net/netip.Prefix.AppendTo":                "go2jsNetipPrefixAppendTo",
		"net/netip.Prefix.AppendBinary":            "go2jsNetipPrefixAppendBinary",
		"net/netip.Prefix.IsSingleIP":              "go2jsNetipPrefixIsSingleIP",
	} {
		shimValueMethods[k] = v
	}
}
