# r/termux post

## Title

Mux-NF: a Nerd Font manager for Termux in one Go binary

## Body

Hey r/termux,

Installing Nerd Fonts here usually means grabbing a zip, digging out the `.ttf` files, and moving them somewhere by hand. I wrote Mux-NF to do that for you, as a TUI.

What it does:

- Search a font list and install with multi-select
- Switch fonts later from a local cache, so it still works offline after the first download
- Stream the archive to a `.part` file and extract only `.ttf`/`.otf`, so a large zip never sits in RAM (phones running Termux don't have much to spare)
- Extract in the background while the TUI keeps animating
- Back up and restore your fonts

It ships as a single native Go binary, so you don't need Node, Go, or git on the device.

Install:

```bash
curl -fsSL https://mux-nf.razael-fox.my.id/install | bash
```

Screenshots: https://mux-nf.razael-fox.my.id
Docs, including build from source: https://mux-nf.razael-fox.my.id/docs
Source, MIT licensed: https://github.com/Razael-Fox/Mux-NF

I'm the author. If something breaks on your device or a specific font won't render, tell me and I'll look at it.
