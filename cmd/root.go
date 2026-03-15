/*
Copyright © 2026 Zoom theoldzoom@proton.me

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"
)

var cfgFile string

type FolderStat struct {
	Name  string
	Path  string
	Bytes int64
	Files int64
}

var rootCmd = &cobra.Command{
	Use:   "gofs",
	Args:  cobra.MaximumNArgs(1),
	Short: "gofs is a tool for viewing the size of files and directories.",
	Example: `
gofs
gofs ~/Downloads
gofs /path/to/directory
`,
	Run: func(cmd *cobra.Command, args []string) {
		target := "."
		if len(args) == 1 {
			target = args[0]
		}
		entries, err := os.ReadDir(target)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		var dirs []string
		for _, entry := range entries {
			if entry.IsDir() {
				dirs = append(dirs, filepath.Join(target, entry.Name()))
			}
		}
		paths := append([]string{target}, dirs...)
		results := make(chan FolderStat)
		errs := make(chan error)
		for _, path := range paths {
			go func(path string) {
				size, err := dirSize(path)
				if err != nil {
					errs <- err
					return
				}
				name := filepath.Base(path)
				if path == target {
					name = target
				}
				results <- FolderStat{
					Name:  name,
					Path:  path,
					Bytes: size,
				}
			}(path)
		}
		var stats []FolderStat
		for range paths {
			select {
			case stat := <-results:
				stats = append(stats, stat)
			case err := <-errs:
				fmt.Println("error:", err)
				return
			}
		}
		sort.Slice(stats, func(i, j int) bool {
			return stats[i].Bytes > stats[j].Bytes
		})
		for _, stat := range stats {
			fmt.Printf("%-8s %s\n", humanSize(stat.Bytes), stat.Name)
		}
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize()
}

func dirSize(path string) (int64, error) {
	var size int64

	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	return size, err
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}

	div, exp := int64(unit), 0
	for value := n / unit; value >= unit; value /= unit {
		div *= unit
		exp++
	}

	suffixes := []string{"KB", "MB", "GB", "TB", "PB"}
	return fmt.Sprintf("%.1f %s", float64(n)/float64(div), suffixes[exp])
}
