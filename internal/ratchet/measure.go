package ratchet

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/mocoarow/repohealth/internal/complexity"
	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/coverage"
	"github.com/mocoarow/repohealth/internal/gitlog"
	"github.com/mocoarow/repohealth/internal/size"
	"github.com/mocoarow/repohealth/internal/source"
	"github.com/mocoarow/repohealth/internal/testinv"
)

// Measurement is what the ratchet compares between two revisions.
type Measurement struct {
	Rev         string    `json:"rev"`
	HasCoverage bool      `json:"hasCoverage"`
	Packages    []Package `json:"packages"`
	Files       []File    `json:"files"`
	// ExcludedLines counts the lines of non-test sources that the exclude patterns left out of Files.
	ExcludedLines int `json:"excludedLines"`
	// CoverageSkipped counts the lcov source records outside Root.
	CoverageSkipped int `json:"coverageSkipped"`
	// TestFuncs inventories the functions of the Go test files.
	TestFuncs    []testinv.Func `json:"testFuncs"`
	HasDecls     bool           `json:"hasDecls"`
	Decls        []testinv.Decl `json:"decls"`
	UnparsedFile string         `json:"unparsedFile"`
}

// Package is a directory holding non-test Go files.
type Package struct {
	Dir     string `json:"dir"`
	Cognits []int  `json:"cognits"`
	// Covered and Lines sum the lcov lines of the package's entries in Files.
	Covered int `json:"covered"`
	Lines   int `json:"lines"`
	// Measured is true when the coverage report has at least one line of the package.
	Measured bool `json:"measured"`
}

// File is a non-test source file that the ratchet measures.
type File struct {
	Path  string      `json:"path"`
	Lang  source.Lang `json:"lang"`
	Lines int         `json:"lines"`
}

// MeasureInput is what Measure needs.
type MeasureInput struct {
	// Root is a git work tree.
	Root  string
	Rules config.Rules
	// Coverage is an lcov report, or nil when there is none.
	Coverage []byte
}

// Measure measures the HEAD commit of the work tree at in.Root, reading the files in the work tree.
func Measure(ctx context.Context, in MeasureInput) (Measurement, error) {
	root, err := filepath.Abs(in.Root)
	if err != nil {
		return Measurement{}, fmt.Errorf("resolve %s: %w", in.Root, err)
	}

	head, err := gitlog.Head(ctx, root)
	if err != nil {
		return Measurement{}, fmt.Errorf("resolve HEAD: %w", err)
	}

	paths, err := gitlog.HeadFiles(ctx, root, head.Hash)
	if err != nil {
		return Measurement{}, fmt.Errorf("list files of %s: %w", head.Hash, err)
	}

	fsys := os.DirFS(root)
	cfg := allAreas(root, in.Rules.Exclude)

	funcs, err := complexity.Go(fsys, cfg, paths)
	if err != nil {
		return Measurement{}, fmt.Errorf("measure go complexity: %w", err)
	}

	sizes, excluded, err := measureSizes(fsys, cfg, allAreas(root, nil), paths)
	if err != nil {
		return Measurement{}, err
	}

	lines, coverageSkipped, err := coverageLines(in.Coverage, root)
	if err != nil {
		return Measurement{}, err
	}

	testFuncs, err := testinv.Go(fsys, cfg, paths)
	if err != nil {
		return Measurement{}, fmt.Errorf("inventory go tests: %w", err)
	}

	decls, unparsed, err := measureDecls(fsys, paths)
	if err != nil {
		return Measurement{}, err
	}

	files := productionFiles(sizes)

	return Measurement{
		Rev:             head.Hash,
		HasCoverage:     in.Coverage != nil,
		Packages:        packages(funcs, files, lines),
		Files:           files,
		ExcludedLines:   excludedLines(cfg, excluded),
		CoverageSkipped: coverageSkipped,
		TestFuncs:       testFuncs,
		HasDecls:        unparsed == "",
		Decls:           decls,
		UnparsedFile:    unparsed,
	}, nil
}

// measureDecls leaves the declarations out when a file does not parse: listing the rest would make
// the declarations of that file look deleted.
func measureDecls(fsys fs.FS, paths []string) ([]testinv.Decl, string, error) {
	decls, err := testinv.Decls(fsys, paths)

	var unparsable *testinv.UnparsableError

	switch {
	case errors.As(err, &unparsable):
		return nil, unparsable.File, nil
	case err != nil:
		return nil, "", fmt.Errorf("list go declarations: %w", err)
	default:
		return decls, "", nil
	}
}

// measureSizes returns the sizes with the exclude patterns applied and without them.
func measureSizes(fsys fs.FS, cfg, unfiltered config.Config, paths []string) (kept, all []size.File, err error) {
	kept, err = size.Measure(fsys, cfg, paths)
	if err != nil {
		return nil, nil, fmt.Errorf("measure sizes: %w", err)
	}

	all, err = size.Measure(fsys, unfiltered, paths)
	if err != nil {
		return nil, nil, fmt.Errorf("measure sizes without exclusion: %w", err)
	}

	return kept, all, nil
}

func allAreas(root string, exclude []string) config.Config {
	return config.Config{
		Root:           root,
		Version:        1,
		Areas:          []config.Area{{Name: "all", Paths: []string{"."}}},
		Groups:         nil,
		Exclude:        exclude,
		StablePackages: nil,
		Coverage:       nil,
		Ratchet:        nil,
	}
}

func coverageLines(data []byte, root string) (map[string]coverage.FileLines, int, error) {
	if data == nil {
		return map[string]coverage.FileLines{}, 0, nil
	}

	lines, skipped, err := coverage.ParseFiles(data, root)
	if err != nil {
		return nil, 0, fmt.Errorf("parse coverage: %w", err)
	}

	return lines, skipped, nil
}

func productionFiles(sizes []size.File) []File {
	files := []File{}

	for _, s := range sizes {
		if !s.Test {
			files = append(files, File{Path: s.Path, Lang: s.Lang, Lines: s.Lines})
		}
	}

	return files
}

func excludedLines(cfg config.Config, unfiltered []size.File) int {
	total := 0

	for _, s := range unfiltered {
		if !s.Test && cfg.Excluded(s.Path) {
			total += s.Lines
		}
	}

	return total
}

func packages(funcs []complexity.Function, files []File, lines map[string]coverage.FileLines) []Package {
	byDir := map[string]*Package{}

	for _, f := range files {
		if f.Lang != source.Go {
			continue
		}

		dir := path.Dir(f.Path)
		if byDir[dir] == nil {
			byDir[dir] = &Package{Dir: dir, Cognits: []int{}, Covered: 0, Lines: 0, Measured: false}
		}

		covered := lines[f.Path]
		byDir[dir].Covered += covered.Covered
		byDir[dir].Lines += covered.Lines
	}

	for _, fn := range funcs {
		if p := byDir[path.Dir(fn.File)]; p != nil {
			p.Cognits = append(p.Cognits, fn.Cognit)
		}
	}

	result := make([]Package, 0, len(byDir))

	for _, p := range byDir {
		p.Measured = p.Lines > 0
		result = append(result, *p)
	}

	slices.SortFunc(result, func(a, b Package) int { return cmp.Compare(a.Dir, b.Dir) })

	return result
}
