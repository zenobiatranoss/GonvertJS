package javascript

import (
	"go/ast"
	"sync"
)

// EmbedFile is one file a //go:embed directive named, held as the bytes it had
// when the program was built.
type EmbedFile struct {
	Name string
	Data []byte
}

// embeds holds the files of each variable that asks for them. The compiler
// reads the directive and fills this in before the variable is written, so the
// emitter can write the value it stands for as a literal.
var embeds struct {
	sync.Mutex
	files map[*ast.ValueSpec][]EmbedFile
}

// ForgetEmbeds drops the files of the directives of one package, so a serve
// that rebuilds a program does not keep every file it has ever read.
func ForgetEmbeds(files map[*ast.ValueSpec][]EmbedFile) {
	if len(files) == 0 {
		return
	}

	embeds.Lock()
	defer embeds.Unlock()

	for spec := range files {
		delete(embeds.files, spec)
	}
}

// RegisterEmbeds records the files a package's directives named.
func RegisterEmbeds(files map[*ast.ValueSpec][]EmbedFile) {
	if len(files) == 0 {
		return
	}

	embeds.Lock()
	defer embeds.Unlock()

	if embeds.files == nil {
		embeds.files = map[*ast.ValueSpec][]EmbedFile{}
	}

	for spec, list := range files {
		embeds.files[spec] = list
	}
}

// embedFiles returns the files of a //go:embed variable, if it has any.
func embedFiles(spec *ast.ValueSpec) ([]EmbedFile, bool) {
	embeds.Lock()
	defer embeds.Unlock()

	files, ok := embeds.files[spec]

	return files, ok
}
