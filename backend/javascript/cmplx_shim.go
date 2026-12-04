package javascript

var cmplxFuncs = map[string]string{
	"Abs":   "go2jsCmplxAbs",
	"Acos":  "go2jsCmplxAcos",
	"Acosh": "go2jsCmplxAcosh",
	"Asin":  "go2jsCmplxAsin",
	"Asinh": "go2jsCmplxAsinh",
	"Atan":  "go2jsCmplxAtan",
	"Atanh": "go2jsCmplxAtanh",
	"Conj":  "go2jsCmplxConj",
	"Cos":   "go2jsCmplxCos",
	"Cosh":  "go2jsCmplxCosh",
	"Cot":   "go2jsCmplxCot",
	"Exp":   "go2jsCmplxExp",
	"Inf":   "go2jsCmplxInf",
	"IsInf": "go2jsCmplxIsInf",
	"IsNaN": "go2jsCmplxIsNaN",
	"Log":   "go2jsCmplxLog",
	"Log10": "go2jsCmplxLog10",
	"NaN":   "go2jsCmplxNaN",
	"Phase": "go2jsCmplxPhase",
	"Polar": "go2jsCmplxPolar",
	"Pow":   "go2jsCmplxPow",
	"Rect":  "go2jsCmplxRect",
	"Sin":   "go2jsCmplxSin",
	"Sinh":  "go2jsCmplxSinh",
	"Sqrt":  "go2jsCmplxSqrt",
	"Tan":   "go2jsCmplxTan",
	"Tanh":  "go2jsCmplxTanh",
}

func init() {
	stdlibFuncMaps["math/cmplx"] = cmplxFuncs
	stdlibPkgAliases["math/cmplx"] = []string{"cmplx"}
}

func cmplxRuntimeSource() string {
	return `
function go2jsCmplxAbs(x){ x=go2jsComplexValue(x); return Math.hypot(x.re, x.im); }
function go2jsCmplxPhase(x){ x=go2jsComplexValue(x); return Math.atan2(x.im, x.re); }
function go2jsCmplxConj(x){ x=go2jsComplexValue(x); return go2jsComplex(x.re, -x.im); }
function go2jsCmplxIsNaN(x){ x=go2jsComplexValue(x); return (Number.isNaN(x.re) && !Number.isFinite(x.im)) || (Number.isNaN(x.im) && !Number.isFinite(x.re)) || (Number.isNaN(x.re) && Number.isNaN(x.im)); }
function go2jsCmplxNaN(){ return go2jsComplex(NaN, NaN); }
function go2jsCmplxInf(){ return go2jsComplex(Infinity, Infinity); }
function go2jsCmplxIsInf(x){ x=go2jsComplexValue(x); return (Number.isFinite(x.re)===false || Number.isFinite(x.im)===false) && !go2jsCmplxIsNaN(x); }
function go2jsCmplxRect(r, theta){ return go2jsComplex(r*Math.cos(theta), r*Math.sin(theta)); }
function go2jsCmplxPolar(x){ x=go2jsComplexValue(x); return [go2jsCmplxAbs(x), go2jsCmplxPhase(x)]; }
function go2jsCmplxExp(x){ x=go2jsComplexValue(x); const r=Math.exp(x.re); return go2jsComplex(r*Math.cos(x.im), r*Math.sin(x.im)); }
function go2jsCmplxLog(x){ x=go2jsComplexValue(x); return go2jsComplex(Math.log(go2jsCmplxAbs(x)), go2jsCmplxPhase(x)); }
function go2jsCmplxLog10(x){ const z=go2jsCmplxLog(x); const ln10=Math.log(10); return go2jsComplex(z.re/ln10, z.im/ln10); }
function go2jsCmplxSqrt(x){ x=go2jsComplexValue(x); if (x.im===0){ if (x.re>=0) return go2jsComplex(Math.sqrt(x.re),0); return go2jsComplex(0, Math.sqrt(-x.re)); } const r=go2jsCmplxAbs(x); const t=Math.sqrt((r+Math.abs(x.re))/2); if (x.re>=0) return go2jsComplex(t, x.im/(2*t)); const im=(x.im>=0?1:-1)*t; return go2jsComplex(Math.abs(x.im)/(2*im), im); }
function go2jsCmplxSin(x){ x=go2jsComplexValue(x); return go2jsComplex(Math.sin(x.re)*Math.cosh(x.im), Math.cos(x.re)*Math.sinh(x.im)); }
function go2jsCmplxCos(x){ x=go2jsComplexValue(x); return go2jsComplex(Math.cos(x.re)*Math.cosh(x.im), -Math.sin(x.re)*Math.sinh(x.im)); }
function go2jsCmplxSinh(x){ x=go2jsComplexValue(x); return go2jsComplex(Math.sinh(x.re)*Math.cos(x.im), Math.cosh(x.re)*Math.sin(x.im)); }
function go2jsCmplxCosh(x){ x=go2jsComplexValue(x); return go2jsComplex(Math.cosh(x.re)*Math.cos(x.im), Math.sinh(x.re)*Math.sin(x.im)); }
function go2jsCmplxTan(x){ return go2jsCmplxDiv(go2jsCmplxSin(x), go2jsCmplxCos(x)); }
function go2jsCmplxTanh(x){ return go2jsCmplxDiv(go2jsCmplxSinh(x), go2jsCmplxCosh(x)); }
function go2jsCmplxCot(x){ return go2jsCmplxDiv(go2jsCmplxCos(x), go2jsCmplxSin(x)); }
function go2jsCmplxDiv(a,b){ a=go2jsComplexValue(a); b=go2jsComplexValue(b); const d=b.re*b.re+b.im*b.im; return go2jsComplex((a.re*b.re+a.im*b.im)/d,(a.im*b.re-a.re*b.im)/d); }
function go2jsCmplxPow(x,y){ if (x.re===0 && x.im===0){ if (y.re===0 && y.im===0) return go2jsComplex(1,0); if (y.re>0 && y.im===0) return go2jsComplex(0,0); } return go2jsCmplxExp(go2jsCmplxMul(y, go2jsCmplxLog(x))); }
function go2jsCmplxMul(a,b){ a=go2jsComplexValue(a); b=go2jsComplexValue(b); return go2jsComplex(a.re*b.re-a.im*b.im, a.re*b.im+a.im*b.re); }
function go2jsCmplxAsin(x){ // asin(x) = -i*log(i*x + sqrt(1-x*x))
  x=go2jsComplexValue(x);
  const ix=go2jsComplex(-x.im,x.re);
  const oneMinus=go2jsComplex(1-(x.re*x.re-x.im*x.im), - (2*x.re*x.im));
  const s=go2jsCmplxSqrt(oneMinus);
  const l=go2jsCmplxLog(go2jsComplex(ix.re+s.re, ix.im+s.im));
  return go2jsComplex(l.im, -l.re);
}
function go2jsCmplxAcos(x){ // acos(x)=pi/2-asin(x)
  const a=go2jsCmplxAsin(x); return go2jsComplex(Math.PI/2-a.re, -a.im);
}
function go2jsCmplxAtan(x){ // atan(x)= (i/2)(log(1-ix)-log(1+ix))
  x=go2jsComplexValue(x);
  const ix=go2jsComplex(-x.im,x.re);
  const l1=go2jsCmplxLog(go2jsComplex(1-ix.re,-ix.im));
  const l2=go2jsCmplxLog(go2jsComplex(1+ix.re,ix.im));
  const diff=go2jsComplex(l1.re-l2.re,l1.im-l2.im);
  return go2jsComplex(-diff.im/2, diff.re/2);
}
function go2jsCmplxAsinh(x){ // asinh(x)=log(x+sqrt(x*x+1))
  x=go2jsComplexValue(x);
  const xx=go2jsCmplxMul(x,x);
  const s=go2jsCmplxSqrt(go2jsComplex(xx.re+1,xx.im));
  return go2jsCmplxLog(go2jsComplex(x.re+s.re,x.im+s.im));
}
function go2jsCmplxAcosh(x){ // acosh(x)=log(x+sqrt(x+1)*sqrt(x-1))
  x=go2jsComplexValue(x);
  const s1=go2jsCmplxSqrt(go2jsComplex(x.re+1,x.im));
  const s2=go2jsCmplxSqrt(go2jsComplex(x.re-1,x.im));
  const p=go2jsCmplxMul(s1,s2);
  return go2jsCmplxLog(go2jsComplex(x.re+p.re,x.im+p.im));
}
function go2jsCmplxAtanh(x){ // atanh(x)=(log(1+x)-log(1-x))/2
  x=go2jsComplexValue(x);
  const l1=go2jsCmplxLog(go2jsComplex(1+x.re,x.im));
  const l2=go2jsCmplxLog(go2jsComplex(1-x.re,-x.im));
  return go2jsComplex((l1.re-l2.re)/2,(l1.im-l2.im)/2);
}
`
}
