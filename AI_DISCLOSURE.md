# AI Disclosure

You are reading a project that was built with AI assistance. This document tells you what that means for Mux-NF, what it does not mean, and how to judge the code.

## What was used

AI-assisted coding tools were used during development of this repository. They helped draft code, tests, documentation, and review suggestions. The main tool was [OpenCode Termux](https://github.com/Hope2333/opencode-termux) with the free `SubQ Savant 1.4` model. Exact dates and model versions are not pinned here: free models are rotated and replaced often, so the model behind a given commit may differ from what is available today.

No percentage of AI-generated code is claimed or estimated. Any such figure would be guesswork, so none is given.

## Who is responsible

The human author, Razael, owns this project. AI tools produced drafts and suggestions; Razael reviews every change, tests it, and decides what ships. The author remains responsible for the correctness, security, and maintenance of the code, including anything an AI tool helped write.

If you find a bug, assume a human accepted it into the tree, not that an AI "did it alone".

## What the CLI does at runtime

Mux-NF does not call any AI service at runtime. It is a Nerd Font manager: it fetches font archives from GitHub over `net/http`, extracts them with `archive/zip`, and installs them for Termux, macOS, or Linux. The only network dependency is GitHub (see [README.md](README.md)). No prompts, no inference, no model API is involved when you run `mux-nf`.

## How to evaluate it

Treat the code as you would any reviewed project:

- Read the source. It is a small Go codebase built on the standard library and the Charmbracelet TUI stack.
- Run the tests: `go test ./...` and `go vet ./...`.
- Check the commit history for context on each change.

AI assistance can introduce subtle mistakes. Review and testing are the safeguard, and you are welcome to scrutinize the result.

## License

Mux-NF is released under the MIT License. See [LICENSE](LICENSE). The license applies to the code regardless of which tools helped write it.
