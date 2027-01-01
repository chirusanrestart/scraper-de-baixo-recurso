package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/chirusanrestart/scraper-de-baixo-recurso/internal/scraper"
)

func main() {
	if len(os.Args) < 2 { usage(); os.Exit(2) }
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	client := scraper.NewClient(scraper.Config{})
	switch os.Args[1] {
	case "version":
		fmt.Printf("scraper %s | node worker: %s\n", scraper.Version, scraper.NodeWorkerStatus())
	case "extract", "images", "playlist":
		if len(os.Args) < 3 { usage(); os.Exit(2) }
		result, err := client.Run(ctx, os.Args[1], os.Args[2])
		if err != nil { fatal(err) }
		writeJSON(result)
	case "dom":
		if len(os.Args) != 3 { usage(); os.Exit(2) }
		result, err := client.InspectDOM(ctx, os.Args[2])
		if err != nil { fatal(err) }
		writeJSON(json.RawMessage(result))
	case "download":
		fs := flag.NewFlagSet("download", flag.ExitOnError)
		output := fs.String("o", "", "arquivo de saída")
		_ = fs.Parse(os.Args[2:])
		if fs.NArg() != 1 || *output == "" { usage(); os.Exit(2) }
		if err := client.Download(ctx, fs.Arg(0), *output); err != nil { fatal(err) }
		fmt.Println("download concluído:", *output)
	default:
		usage(); os.Exit(2)
	}
}

func writeJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil { fatal(err) }
}
func fatal(err error) { fmt.Fprintln(os.Stderr, "erro:", err); os.Exit(1) }
func usage() {
	fmt.Fprintln(os.Stderr, "uso: scraper <version|extract URL|images URL|playlist URL|dom URL|download URL -o FILE>")
}
