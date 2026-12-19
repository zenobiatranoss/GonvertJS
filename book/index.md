# GonvertJS

GonvertJS (the `go2js` tool) compiles Go to JavaScript. This is its documentation.
Everything in it is the markdown that already lives in the repository, so what you
read here is what is on the `main` branch.

[Playground](playground/) · [source on GitHub](https://github.com/zenobiatranoss/GonvertJS) · [changelog](changelog.md)

## Where to start

| If you want to... | Read |
| --- | --- |
| build it and compile a first program | [the Guide](guide.md) |
| call an npm package from Go | [Calling JavaScript libraries from Go](bind.md) |
| see programs that compile and what they print | [Examples](examples.md) |
| call Go from plain JavaScript | [Exporting Go functions to JavaScript](exporting-functions.md) |
| know whether a package you use will work | [Standard library support](stdlib-support.md) and [Go libraries that compile](library-compat.md) |
| know where it bends before you rely on it | [Limitations](limitations.md) |
| find your way around the compiler | [How it works](architecture.md) |

## Conventions

- Code blocks are Go unless the first line of the block says otherwise.
- Commands are written for a Unix shell and are run from the root of the repository.
- A path such as `backend/javascript/runtime.go` is relative to that same root, and
  links to the file on GitHub.
- The search box (press <kbd>S</kbd> or <kbd>/</kbd>) looks through every chapter.
