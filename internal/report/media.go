package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/markrobsonai/machine_report/internal/graph"
	"github.com/markrobsonai/machine_report/internal/perm"
)

const (
	OutputGraph = "graph"
	OutputImage = "image"
)

// Media maps a step key to PNG (or other image) bytes shown under that step.
type Media map[string][][]byte

// Artifact is a generated or copied file included in the output zip.
type Artifact struct {
	ZipName string
	Path    string
}

func MediaKey(subName string, index int) string {
	return fmt.Sprintf("%s#%d", subName, index)
}

func resolveDataPath(baseDir, dataPath string) string {
	if dataPath == "" || filepath.IsAbs(dataPath) {
		return dataPath
	}
	if baseDir == "" {
		return dataPath
	}
	return filepath.Join(baseDir, dataPath)
}

// PrepareMedia builds graphs and copies images for steps that need them.
func PrepareMedia(rep *Report, baseDir, workDir string) (Media, []Artifact, error) {
	if err := os.MkdirAll(workDir, perm.OwnerRWXGroupRXOtherRX); err != nil {
		return nil, nil, err
	}
	media := make(Media)
	var artifacts []Artifact

	addSteps := func(subName string, steps []Step) error {
		for _, s := range steps {
			arts, imgs, err := prepareStep(s, baseDir, workDir, subName)
			if err != nil {
				return err
			}
			if len(imgs) > 0 {
				media[MediaKey(subName, s.Index)] = imgs
			}
			artifacts = append(artifacts, arts...)
		}
		return nil
	}

	if err := addSteps("", rep.Process.Steps); err != nil {
		return nil, nil, err
	}
	for _, sub := range rep.Process.SubProcesses {
		if err := addSteps(sub.Name, sub.Steps); err != nil {
			return nil, nil, err
		}
	}
	return media, artifacts, nil
}

func prepareStep(s Step, baseDir, workDir, subName string) ([]Artifact, [][]byte, error) {
	switch s.OutputType {
	case OutputGraph:
		if s.DataPath == "" {
			return nil, nil, fmt.Errorf("step %d graph is missing dataPath", s.Index)
		}
		csvPath := resolveDataPath(baseDir, s.DataPath)
		prefix := stepFilePrefix(subName, s.Index, stringsTrimExtLocal(filepath.Base(s.DataPath)))
		dest := filepath.Join(workDir, prefix)
		if err := os.MkdirAll(dest, perm.OwnerRWXGroupRXOtherRX); err != nil {
			return nil, nil, err
		}
		pngs, err := graph.PlotCSV(csvPath, dest, s.Format)
		if err != nil {
			return nil, nil, fmt.Errorf("step %d graph: %w", s.Index, err)
		}
		return loadArtifacts(pngs, "graphs/"+prefix)
	case OutputImage:
		if s.DataPath == "" {
			return nil, nil, fmt.Errorf("step %d image is missing dataPath", s.Index)
		}
		src := resolveDataPath(baseDir, s.DataPath)
		data, err := os.ReadFile(src)
		if err != nil {
			return nil, nil, fmt.Errorf("step %d image: %w", s.Index, err)
		}
		name := stepFilePrefix(subName, s.Index, filepath.Base(s.DataPath))
		dest := filepath.Join(workDir, name)
		if err := os.WriteFile(dest, data, perm.OwnerRWGroupROtherR); err != nil {
			return nil, nil, err
		}
		return []Artifact{{ZipName: "images/" + name, Path: dest}}, [][]byte{data}, nil
	default:
		return nil, nil, nil
	}
}

func loadArtifacts(paths []string, zipDir string) ([]Artifact, [][]byte, error) {
	arts := make([]Artifact, 0, len(paths))
	imgs := make([][]byte, 0, len(paths))
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, nil, err
		}
		arts = append(arts, Artifact{ZipName: zipDir + "/" + filepath.Base(p), Path: p})
		imgs = append(imgs, data)
	}
	return arts, imgs, nil
}

func stepFilePrefix(subName string, index int, name string) string {
	sub := subName
	if sub == "" {
		sub = "process"
	}
	sub = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|', ' ':
			return '_'
		default:
			return r
		}
	}, sub)
	return fmt.Sprintf("%s_step%d_%s", sub, index, name)
}

func stringsTrimExtLocal(name string) string {
	ext := filepath.Ext(name)
	if ext == "" {
		return name
	}
	return name[:len(name)-len(ext)]
}
