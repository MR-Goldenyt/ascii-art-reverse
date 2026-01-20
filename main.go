package main

import (
	"ascii-art-reverse/core"
	"fmt"
	"os"
)

func main() {
	// 1. Initialize options with default banner
	initialOpts := core.RenderOptions{
		BannerName: "standard",
	}

	// 2. Run the recursive parser
	options, err := core.ParseRecursive(os.Args[1:], initialOpts)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		core.UsageMessage(1)
		return
	}

	// 3. Basic validation: Ensure we at least have a string to render
	if !options.IsReverse && options.InputString == "" {
		core.UsageMessage(0)
		return
	}

	// 4. Load the banner file
	fontLines := core.LoadBanner(options.BannerName)
	if fontLines == nil {
		fmt.Printf("Error: could not load banner %q\n", options.BannerName)
		return
	}

	// 5. Handle reverse operation
	if options.IsReverse {
		res, err := core.RunReverse(options.ReversePath)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		fmt.Println(res)
		return
	}

	// 6. Split input into segments (handling literal \n)
	segments := core.SplitSegments(options.InputString)

	// 7. Validate that all characters are within the printable ASCII range
	if !core.ValidateString(segments, fontLines) {
		return
	}

	// 8. Render the output (to Terminal or File based on OutputPath)
	core.RenderArt(segments, options, fontLines)
}
