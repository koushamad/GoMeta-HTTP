package ui

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
)

// PrintBanner prints a colorful banner
func PrintBanner() {
	cyan := color.New(color.FgCyan, color.Bold).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Println()
	fmt.Printf("  %s\n", cyan("╔══════════════════════════════════════╗"))
	fmt.Printf("  %s\n", cyan("║")+"          "+color.HiCyanString("GoMeta Code Generator")+"          "+cyan("║"))
	fmt.Printf("  %s\n", cyan("╚══════════════════════════════════════╝"))
	fmt.Printf("  %s\n", gray("  Building your application..."))
	fmt.Println()
}

// PrintSuccess prints a success banner with app info
func PrintSuccess(apps []AppInfo) {
	green := color.New(color.FgGreen, color.Bold).SprintFunc()
	cyan := color.New(color.FgCyan).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()
	white := color.New(color.FgWhite, color.Bold).SprintFunc()

	// Print decorative line
	fmt.Println()
	fmt.Println("  " + strings.Repeat("═", 50))
	fmt.Println()

	// Success message with animation
	fmt.Printf("  %s  %s\n\n", green("✓"), white("Build Completed Successfully!"))

	if len(apps) > 0 {
		fmt.Printf("  %s\n\n", gray(fmt.Sprintf("%d application(s) ready to run:", len(apps))))

		for i, app := range apps {
			fmt.Printf("  %s %s\n", cyan("•"), white(app.Name))
			fmt.Printf("    %s %s\n", gray("📦 Binary:"), cyan(app.Binary))
			fmt.Printf("    %s %s", gray("🚀 Run:"), green(app.RunCommand))
			if i < len(apps)-1 {
				fmt.Print("\n\n")
			} else {
				fmt.Println()
			}
		}
	}

	// Bottom decorative line
	fmt.Println()
	fmt.Println("  " + strings.Repeat("═", 50))
	fmt.Println()
}

// AppInfo contains information about a built application
type AppInfo struct {
	Name       string
	Binary     string
	RunCommand string
}

// PrintError prints an error banner
func PrintError(err error) {
	red := color.New(color.FgRed, color.Bold).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Println()
	fmt.Printf("%s Build failed!\n\n", red("✗"))
	fmt.Printf("%s\n", gray(err.Error()))
	fmt.Println()
}

// PrintHeader prints a section header
func PrintHeader(title string) {
	cyan := color.New(color.FgCyan, color.Bold).SprintFunc()
	line := strings.Repeat("─", len(title)+4)

	fmt.Printf("\n%s\n", cyan(line))
	fmt.Printf("%s\n", cyan("  "+title))
	fmt.Printf("%s\n\n", cyan(line))
}

// PrintDivider prints a simple divider
func PrintDivider() {
	gray := color.New(color.FgHiBlack).SprintFunc()
	fmt.Printf("%s\n", gray("  ────────────────────────────────────────"))
}
