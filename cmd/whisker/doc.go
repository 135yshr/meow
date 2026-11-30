// Command whisker provides the CLI for compiling and running .wsk files —
// Whisker, the plain-spoken dialect of Meow (docs/whisker/spec.md).
//
// # Usage
//
//	whisker run <file.wsk>              Run a .wsk file
//	whisker build <file.wsk> [-o name]  Build a binary
//	whisker transpile <file.wsk>        Show generated Go code
//	whisker test [files...]             Run _test.wsk files
//	whisker fmt [-w] <files...>         Format .wsk source files
//	whisker lint [files/patterns...]    Run static analysis
//	whisker version                     Show version info
//	whisker help [command]              Show help for a command
//	whisker <file.wsk>                  Shorthand for 'whisker run'
//
// # Flags
//
//	--verbose, -v    Enable debug logging
package main
