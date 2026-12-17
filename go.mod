module github.com/hglasswater-boop/romaji

// A native port of the Pykakasi 2.3.0 Hepburn path (GPL-3.0-or-later; see COPYING and NOTICE). The
// embedded dictionary and the case fixture are generated from the pinned library inside the app
// container - evidence/ carries the reference source, the two generators, and the hash chains. Nothing
// about a Go upgrade changes the conversion rules, but this names the toolchain the package was
// verified with - the same one github_backup-go builds with - so that "green here" and "green there"
// mean the same build.
go 1.27.4
