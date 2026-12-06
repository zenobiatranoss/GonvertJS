package main

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func (s *site) fixedPages() {
	s.pages = append(s.pages,
		&page{
			path: "index.html", home: true, section: "home",
			title: "gonvertjs: go to javascript transpiler",
			desc:  "gonvertjs (also go2js) is a go to javascript transpiler written in go. write go, get readable javascript, call npm libraries from go, try it in the playground.",
			body:  template.HTML(s.landing()),
		},
		&page{
			path: "compare.html", section: "compare", title: "gonvertjs vs gopherjs and webassembly",
			desc: "gonvertjs next to gopherjs and go compiled to webassembly: maturity, output, npm interop, and when to pick which.",
			body: template.HTML(compare),
		},
		&page{
			path: "download.html", section: "download", title: "install gonvertjs",
			desc: "install gonvertjs (go2js): build from source with go, or grab a release binary for linux, macos or windows.",
			body: template.HTML(download),
		},
		&page{
			path: "404.html", section: "", title: "not found",
			desc: "nothing here.",
			body: template.HTML(`<div class="wrap prose" style="padding:80px 0"><h1>not found</h1><p>nothing here. try the <a href="/GonvertJS/docs/">docs</a> or the <a href="/GonvertJS/">home page</a>.</p></div>`),
		},
	)
}

func escapeFile(name string) string {
	data, err := os.ReadFile(name)
	if err != nil {
		fatal(err.Error())
	}

	return html.EscapeString(strings.TrimRight(string(data), "\n"))
}

func (s *site) landing() string {
	return `
<section class="hero wrap">
  <h1>GonvertJS</h1>
  <p class="lead">go to javascript transpiler. the command is <code>go2js</code>. it type-checks your go and writes js that runs in node or a browser.</p>
  <div class="actions">
    <a class="button primary" href="playground/">open the playground</a>
    <a class="button" href="docs/guide.html">read the guide</a>
    <a class="button" href="` + repoURL + `">GitHub</a>
  </div>
  <p class="notice">experimental and mostly one persons work. gopherjs is way more mature. <a href="compare.html">when to pick which.</a></p>
</section>

<section class="section wrap">
  <h2>example</h2>
  <p class="sub">a go program and a piece of the js it makes. a small runtime covers what js doesnt have, like goroutines.</p>
  <div class="pair">
    <div><h4>main.go</h4><pre><code class="language-go">` + escapeFile("site/demo/main.go") + `</code></pre></div>
    <div><h4>javascript (excerpt)</h4><pre><code class="language-js">` + escapeFile("site/demo/excerpt.js") + `</code></pre></div>
  </div>
  <pre><code class="language-sh">go2js demo.go -o demo.mjs
node demo.mjs
# 14 12</code></pre>
</section>

<section class="section wrap">
  <h2>what you get</h2>
  <ul>
    <li>type checking follows the go type checker, so bad code fails at compile time with a go error.</li>
    <li>integers stay integers (bigint when they outgrow doubles). <code>defer</code>, <code>panic</code>, goroutines, channels, <code>select</code>, interfaces and generics behave like go.</li>
    <li>output is plain js with sourcemaps. stack traces name go functions and lines.</li>
    <li><code>go2js bind</code> reads an npm packages <code>.d.ts</code> files and writes go declarations for it.</li>
    <li>a good part of the standard library works: <code>fmt</code>, <code>os</code>, <code>net/http</code>, <code>encoding/json</code>, <code>time</code>, <code>sync</code>, <code>reflect</code>. see <a href="docs/stdlib-support.html">the list</a>, and whats missing is in the limitations.</li>
    <li>a function marked with a comment can be called from js. see <a href="docs/exporting-functions.html">exporting functions</a>.</li>
    <li>output works as es modules, commonjs or a script tag. the compiler also runs in the browser as webassembly.</li>
  </ul>
</section>

<section class="section wrap">
  <h2>using npm packages</h2>
  <pre><code class="language-sh">npm install three @types/three
go2js bind -o stubs three
go2js -stubs stubs -shim stubs/three.js -module commonjs -o program.js .
node program.js</code></pre>
  <pre><code class="language-go">import "npm/three"

v := three.NewVector3(3, 4, 0)
fmt.Println(v.Length()) // 5

scene := three.NewScene()
scene.Add(three.NewMesh(three.NewBoxGeometry(1, 1, 1, 1, 1, 1), three.NewMeshBasicMaterial()))</code></pre>
  <p><a href="docs/bind.html">how bind works</a> · <a href="docs/compat.html">what its been tried on</a></p>
</section>

<section class="section wrap">
  <h2>start</h2>
  <p><a href="download.html">install</a> · <a href="playground/">playground</a> · <a href="docs/guide.html">guide</a> · <a href="examples/">examples</a> · <a href="docs/limitations.html">limitations</a></p>
</section>
`
}

const compare = `
<div class="wrap prose" style="padding:46px 0 70px;max-width:980px">
<h1>gonvertjs, gopherjs and webassembly</h1>
<p>three ways to run go in a js environment. they solve different problems and for a lot of projects gonvertjs is not the answer. heres where.</p>

<table class="compare">
<thead><tr><th></th><th>gonvertjs (go2js)</th><th>gopherjs</th><th>go to webassembly</th></tr></thead>
<tbody>
<tr><td>output</td><td>readable js (es2022) plus a runtime</td><td>js</td><td>a <code>.wasm</code> file plus js glue</td></tr>
<tr><td>maturity</td><td>experimental, young, mostly one maintainer</td><td>years of use, broad coverage</td><td>official go toolchain target</td></tr>
<tr><td>standard library</td><td>part of it, see <a href="docs/stdlib-support.html">the list</a></td><td>most of it</td><td>all of it, inside the binary</td></tr>
<tr><td>call npm libraries</td><td><code>go2js bind</code> writes typed go declarations from <code>.d.ts</code> files</td><td>hand written bindings (<code>js.Global</code>)</td><td>through <code>syscall/js</code>, untyped</td></tr>
<tr><td>call go from js</td><td>comment a function and its a plain js function</td><td>export through <code>js.Module</code></td><td>register a <code>js.Func</code></td></tr>
<tr><td>small program size</td><td>a runtime that can be minified and pruned</td><td>biggish</td><td>megabytes unless you use tinygo</td></tr>
<tr><td>goroutines</td><td>cooperative, on generators</td><td>cooperative</td><td>real scheduler, one thread</td></tr>
<tr><td>debugging</td><td>readable output, sourcemaps, go stack traces</td><td>sourcemaps</td><td>dwarf in some tools</td></tr>
<tr><td>checked against go</td><td>parity tests run each program both ways, plus part of go's own <code>// run</code> tests</td><td>runs go's own test suite</td><td>is go</td></tr>
</tbody></table>

<h2>pick gopherjs if</h2>
<ul><li>you need wide standard library coverage, or a library that leans on reflection and weird packages.</li><li>you want something lots of projects already rely on.</li></ul>

<h2>pick webassembly if</h2>
<ul><li>you need the real go runtime behavior, goroutine scheduling included, and can live with the size.</li><li>the work is heavy compute and the js side is thin.</li></ul>

<h2>pick gonvertjs if</h2>
<ul><li>you want output a person can read and debug, that fits an existing js build.</li><li>you want typed go access to an npm package without writing bindings by hand.</li><li>youre just exploring go to js and dont mind reporting bugs.</li></ul>

<p>see <a href="docs/limitations.html">the limitations</a> for exactly where gonvertjs bends. other projects change, check their own pages before deciding.</p>
</div>
`

const download = `
<div class="wrap prose" style="padding:46px 0 70px;max-width:860px">
<h1>install gonvertjs</h1>
<p>you need <strong>go 1.24 or newer</strong> to build it and <strong>node</strong> to run what it writes (any es2022 runtime works). no third-party go dependencies.</p>

<h2>build from source</h2>
<pre><code class="language-sh">git clone ` + repoURL + `
cd GonvertJS
go build -o go2js ./cmd/go2js
./go2js version</code></pre>

<h2>or install with go</h2>
<pre><code class="language-sh">go install github.com/zenobiatranoss/GonvertJS/cmd/go2js@latest</code></pre>

<h2>release binaries</h2>
<p>every release has binaries for linux, macos and windows and a <code>SHA256SUMS</code> file. <a href="` + repoURL + `/releases">open the releases page</a>, download the one for your system and check it:</p>
<pre><code class="language-sh">sha256sum -c SHA256SUMS --ignore-missing</code></pre>

<h2>first program</h2>
<pre><code class="language-go">package main

import "fmt"

func main() {
	fmt.Println("hello, world from Go")
}</code></pre>
<pre><code class="language-sh">go2js hello.go -o hello.mjs
node hello.mjs</code></pre>

<h2>no install</h2>
<p>the <a href="playground/">playground</a> runs the compiler in your browser.</p>
</div>
`

var nav = []struct{ Title, Path, Section string }{
	{"guide", "docs/guide.html", "docs"},
	{"docs", "docs/", "docs"},
	{"examples", "examples/", "examples"},
	{"compare", "compare.html", "compare"},
	{"install", "download.html", "download"},
	{"playground", "playground/", "playground"},
}

type view struct {
	Page    *page
	Base    string
	Nav     []navItem
	Side    []sideGroup
	Canon   string
	JSONLD  template.JS
	Repo    string
	Source  string
	HasEdit bool
}

type navItem struct {
	Title, Href string
	Current     bool
}

type sideGroup struct {
	Title string
	Items []navItem
}

var layout = template.Must(template.New("layout").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Page.Title}}{{if not .Page.Home}} | GonvertJS{{end}}</title>
<meta name="description" content="{{.Page.Desc}}">
<meta name="google-site-verification" content="dmFc2ASwEWhFOmfOPuVBk1MS13NzZpwJ867hl3yKVuY">
<link rel="canonical" href="{{.Canon}}">
<meta property="og:title" content="{{.Page.Title}}">
<meta property="og:description" content="{{.Page.Desc}}">
<meta property="og:type" content="website">
<meta property="og:url" content="{{.Canon}}">
<meta property="og:image" content="` + siteURL + `/assets/go2jslog.png">
<meta name="twitter:card" content="summary">
<link rel="icon" type="image/png" href="{{.Base}}assets/go2jslog.png">
<script>try{var t=localStorage.getItem("gonvertjs-theme")||(matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light");document.documentElement.setAttribute("data-theme",t)}catch(e){}</script>
<link rel="stylesheet" href="{{.Base}}assets/style.css">
{{if .JSONLD}}<script type="application/ld+json">{{.JSONLD}}</script>{{end}}
</head>
<body>
<header class="top"><div class="top-inner">
  <a class="brand" href="{{.Base}}"><img src="{{.Base}}assets/go2jslog.png" alt="GonvertJS logo"><span>GonvertJS</span></a>
  <nav class="nav" aria-label="Main">{{range .Nav}}<a href="{{.Href}}"{{if .Current}} class="current" aria-current="page"{{end}}>{{.Title}}</a>{{end}}<a href="{{.Repo}}" rel="noopener">github</a></nav>
  <div class="tools"><button class="icon-button theme-toggle" type="button" aria-label="Switch between light and dark">theme</button><button class="menu-toggle" type="button" aria-label="Menu">menu</button></div>
</div></header>
<main>
{{if .Page.DocsNav}}<div class="wrap docs">
  <aside class="side" aria-label="Documentation">{{range .Side}}<h5>{{.Title}}</h5>{{range .Items}}<a href="{{.Href}}"{{if .Current}} class="current"{{end}}>{{.Title}}</a>{{end}}{{end}}</aside>
  <article class="prose">{{.Page.Body}}
    {{if .HasEdit}}<p class="edit"><a href="{{.Repo}}/edit/main/{{.Source}}">edit this page on github</a></p>{{end}}
    {{if or .Page.Prev .Page.Next}}<nav class="pager">{{if .Page.Prev}}<a href="{{.Base}}{{.Page.Prev.Path}}">← {{.Page.Prev.Title}}</a>{{else}}<span></span>{{end}}{{if .Page.Next}}<a href="{{.Base}}{{.Page.Next.Path}}">{{.Page.Next.Title}} →</a>{{end}}</nav>{{end}}
  </article>
</div>{{else if eq .Page.Section "examples"}}<div class="wrap prose" style="padding:40px 0 70px">{{.Page.Body}}</div>
{{else}}{{.Page.Body}}{{end}}
</main>
<footer class="site"><div class="wrap"><div class="cols">
  <div><h5>GonvertJS</h5><span>go to js transpiler. mit licensed.</span></div>
  <div><h5>learn</h5><a href="{{.Base}}docs/guide.html">guide</a><a href="{{.Base}}docs/bind.html">go2js bind</a><a href="{{.Base}}examples/">examples</a></div>
  <div><h5>project</h5><a href="{{.Repo}}">github</a><a href="{{.Repo}}/releases">releases</a><a href="{{.Base}}docs/changelog.html">changelog</a></div>
  <div><h5>try</h5><a href="{{.Base}}playground/">playground</a><a href="{{.Base}}compare.html">gonvertjs vs gopherjs</a></div>
</div></div></footer>
<script src="{{.Base}}assets/highlight.js"></script>
<script src="{{.Base}}assets/site.js"></script>
</body>
</html>
`))

// accessors, so the template can call them
func (p *page) Body() template.HTML { return p.body }
func (p *page) Home() bool          { return p.home }
func (p *page) DocsNav() bool       { return p.docsNav }
func (p *page) Title() string       { return p.title }
func (p *page) Desc() string        { return p.desc }
func (p *page) Section() string     { return p.section }
func (p *page) Prev() *link         { return p.prev }
func (p *page) Next() *link         { return p.next }

func (s *site) view(p *page) view {
	depth := strings.Count(p.path, "/")
	base := strings.Repeat("../", depth)

	v := view{Page: p, Base: base, Repo: repoURL, Canon: siteURL + "/" + strings.TrimSuffix(p.path, "index.html"), Source: p.source, HasEdit: p.source != "" && p.docsNav}

	for _, item := range nav {
		v.Nav = append(v.Nav, navItem{Title: item.Title, Href: base + item.Path, Current: item.Section == p.section && (item.Path != "docs/" || p.path == "docs/index.html") && (item.Path != "docs/guide.html" || p.path == "docs/guide.html")})
	}

	if p.docsNav {
		group := func(title string, paths ...string) sideGroup {
			g := sideGroup{Title: title}

			for _, d := range s.docs {
				for _, want := range paths {
					if d.path == want {
						g.Items = append(g.Items, navItem{Title: d.title, Href: base + d.path, Current: d.path == p.path})
					}
				}
			}

			return g
		}

		v.Side = []sideGroup{
			{Title: "start", Items: []navItem{{Title: "overview", Href: base + "docs/", Current: p.path == "docs/index.html"}}},
			group("learn", "docs/guide.html", "docs/bind.html", "docs/exporting-functions.html"),
			group("reference", "docs/stdlib-support.html", "docs/compat.html", "docs/limitations.html", "docs/troubleshooting.html"),
			group("project", "docs/architecture.html", "docs/roadmap.html", "docs/release-process.html", "docs/changelog.html", "docs/contributing.html"),
		}
	}

	if p.home {
		v.JSONLD = template.JS(`{"@context":"https://schema.org","@type":"SoftwareApplication","name":"GonvertJS","alternateName":["gonvert js","go2js"],"applicationCategory":"DeveloperApplication","operatingSystem":"Linux, macOS, Windows","description":"A Go-to-JavaScript transpiler written in Go.","url":"` + siteURL + `/","codeRepository":"` + repoURL + `","offers":{"@type":"Offer","price":"0","priceCurrency":"USD"}}`)
	}

	return v
}

func (s *site) write() error {
	if err := os.RemoveAll(s.out); err != nil {
		return err
	}

	for _, p := range s.pages {
		var buffer bytes.Buffer

		if err := layout.Execute(&buffer, s.view(p)); err != nil {
			return fmt.Errorf("%s: %w", p.path, err)
		}

		target := filepath.Join(s.out, filepath.FromSlash(p.path))

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}

		if err := os.WriteFile(target, buffer.Bytes(), 0o644); err != nil {
			return err
		}
	}

	for name, source := range map[string]string{
		"assets/style.css":    "site/assets/style.css",
		"assets/site.js":      "site/assets/site.js",
		"assets/highlight.js": "site/assets/highlight.js",
		"assets/go2jslog.png": "site/assets/go2jslog.png",
	} {
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}

		target := filepath.Join(s.out, name)

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}

		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}

	var sitemap strings.Builder

	sitemap.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")

	for _, p := range s.pages {
		if p.path == "404.html" {
			continue
		}

		sitemap.WriteString("  <url><loc>" + siteURL + "/" + strings.TrimSuffix(p.path, "index.html") + "</loc></url>\n")
	}

	sitemap.WriteString("  <url><loc>" + siteURL + "/playground/</loc></url>\n</urlset>\n")

	files := map[string]string{
		"sitemap.xml": sitemap.String(),
		"robots.txt":  "User-agent: *\nAllow: /\n\nSitemap: " + siteURL + "/sitemap.xml\n",
		".nojekyll":   "",
	}

	for name, content := range files {
		if err := os.WriteFile(path.Join(s.out, name), []byte(content), 0o644); err != nil {
			return err
		}
	}

	return nil
}
