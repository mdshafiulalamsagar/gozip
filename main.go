package main

import (
	"archive/zip"
	"fmt"
	"os"

	"github.com/mdshafiulalamsagar/gozip/zipcore"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "create":
		runCreate(os.Args[2:])
	case "extract":
		runExtract(os.Args[2:])
	case "list":
		runList(os.Args[2:])
	case "info":
		runInfo(os.Args[2:])
	case "verify":
		runVerify(os.Args[2:])
	case "update":
		runUpdate(os.Args[2:])
	case "delete":
		runDelete(os.Args[2:])
	case "version", "--version":
		fmt.Println("gozip", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Println(red("unknown command:"), os.Args[1])
		fmt.Println()
		printUsage()
		os.Exit(1)
	}
}

// parseProgress pulls out -p / --progress from args and returns
// the boolean plus the remaining args.
func parseProgress(args []string) (bool, []string) {
	progress := false
	var rest []string
	for _, a := range args {
		if a == "-p" || a == "--progress" {
			progress = true
		} else {
			rest = append(rest, a)
		}
	}
	return progress, rest
}

func runCreate(args []string) {
	showProgress, rest := parseProgress(args)
	if len(rest) < 2 {
		fmt.Println("usage: gozip create [-p] <dest.zip> <file1> [file2 ...]")
		os.Exit(1)
	}

	dest := rest[0]
	paths := rest[1:]

	var p *zipcore.Progress
	if showProgress {
		p = zipcore.NewProgress("creating")
	}

	if err := zipcore.CreateZipFromPathsWithProgress(dest, paths, p); err != nil {
		if p != nil {
			fmt.Fprintln(os.Stderr)
		}
		fmt.Println(red("create failed:"), err)
		os.Exit(1)
	}
	fmt.Println(green("created:"), dest)
}

func runExtract(args []string) {
	showProgress, rest := parseProgress(args)
	if len(rest) < 2 {
		fmt.Println("usage: gozip extract [-p] <source.zip> <destDir>")
		os.Exit(1)
	}

	var p *zipcore.Progress
	if showProgress {
		p = zipcore.NewProgress("extracting")
	}

	if err := zipcore.ExtractZipWithProgress(rest[0], rest[1], p); err != nil {
		if p != nil {
			fmt.Fprintln(os.Stderr)
		}
		fmt.Println(red("extract failed:"), err)
		os.Exit(1)
	}
	fmt.Println(green("extracted:"), rest[1])
}

func runList(args []string) {
	if len(args) < 1 {
		fmt.Println("usage: gozip list <source.zip>")
		os.Exit(1)
	}

	entries, err := zipcore.ListZip(args[0])
	if err != nil {
		fmt.Println(red("list failed:"), err)
		os.Exit(1)
	}

	fmt.Printf("%-40s %10s %10s %8s\n", "NAME", "ORIGINAL", "COMPRESSED", "METHOD")
	for _, e := range entries {
		method := "deflate"
		if e.Method == zip.Store {
			method = "store"
		}
		fmt.Printf("%-40s %10d %10d %8s\n", e.Name, e.OriginalSize, e.CompressedSize, method)
	}
}

func runInfo(args []string) {
	if len(args) < 1 {
		fmt.Println("usage: gozip info <source.zip>")
		os.Exit(1)
	}

	s, err := zipcore.SummarizeZip(args[0])
	if err != nil {
		fmt.Println(red("info failed:"), err)
		os.Exit(1)
	}

	fmt.Println(bold("file:"), args[0])
	fmt.Println(bold("files:"), s.FileCount)
	fmt.Println(bold("original size:"), s.TotalOriginal, "bytes")
	fmt.Println(bold("compressed size:"), s.TotalCompressed, "bytes")
	fmt.Println(bold("saved:"), green(fmt.Sprint(s.SavedBytes))+" bytes")
	fmt.Printf("%s %.2f%%\n", bold("saved percent:"), s.SavedPercent)
}

func runVerify(args []string) {
	if len(args) < 1 {
		fmt.Println("usage: gozip verify <source.zip>")
		os.Exit(1)
	}

	problems, err := zipcore.VerifyZip(args[0])
	if err != nil {
		fmt.Println(red("verify failed:"), err)
		os.Exit(1)
	}

	if len(problems) == 0 {
		fmt.Println(green("OK:"), "all entries verified")
		return
	}

	fmt.Println(yellow("problems found:"))
	for _, p := range problems {
		fmt.Println("  -", p)
	}
	os.Exit(1)
}

func runUpdate(args []string) {
	if len(args) < 2 {
		fmt.Println("usage: gozip update <target.zip> <file1> [file2 ...]")
		os.Exit(1)
	}

	zipPath := args[0]
	addPaths := args[1:]

	if err := zipcore.UpdateZip(zipPath, addPaths); err != nil {
		fmt.Println(red("update failed:"), err)
		os.Exit(1)
	}
	fmt.Println(green("updated:"), zipPath)
}

func runDelete(args []string) {
	if len(args) < 2 {
		fmt.Println("usage: gozip delete <target.zip> <name1> [name2 ...]")
		os.Exit(1)
	}

	zipPath := args[0]
	names := args[1:]

	removed, err := zipcore.DeleteFromZip(zipPath, names)
	if err != nil {
		fmt.Println(red("delete failed:"), err)
		os.Exit(1)
	}

	fmt.Printf("%s %d entr%s from %s\n",
		green("removed:"), removed, plural(removed), zipPath)
}

// plural returns "y" for 1 and "ies" otherwise.
func plural(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}

func printUsage() {
	showBanner()
	fmt.Println()
	fmt.Println(bold("USAGE"))
	fmt.Println("  gozip <command> [options] [args...]")
	fmt.Println()
	fmt.Println(bold("COMMANDS"))
	fmt.Printf("  %-34s %s\n", cyan("create <dest.zip> <path...>"), "Create a new zip")
	fmt.Printf("  %-34s %s\n", cyan("extract <source.zip> <dir>"), "Extract a zip to a folder")
	fmt.Printf("  %-34s %s\n", cyan("list <source.zip>"), "Show entries in a zip")
	fmt.Printf("  %-34s %s\n", cyan("info <source.zip>"), "Show size summary")
	fmt.Printf("  %-34s %s\n", cyan("verify <source.zip>"), "Check every entry's CRC")
	fmt.Printf("  %-34s %s\n", cyan("update <target.zip> <path...>"), "Add or replace entries")
	fmt.Printf("  %-34s %s\n", cyan("delete <target.zip> <name...>"), "Remove named entries")
	fmt.Printf("  %-34s %s\n", cyan("version"), "Show version")
	fmt.Printf("  %-34s %s\n", cyan("help"), "Show this message")
	fmt.Println()
	fmt.Println(bold("OPTIONS"))
	fmt.Printf("  %-34s %s\n", cyan("-p, --progress"), "Show progress for create and extract")
	fmt.Println()
	fmt.Println(bold("EXAMPLES"))
	fmt.Println("  gozip create out.zip a.txt b.txt")
	fmt.Println("  gozip create -p backup.zip docs/")
	fmt.Println("  gozip extract -p backup.zip ./restored")
	fmt.Println("  gozip update backup.zip newfile.txt")
	fmt.Println("  gozip delete backup.zip a.txt")
}