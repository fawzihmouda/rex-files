// Package icons resolves file and folder icons from a Material Icon Theme
// manifest, following VS Code's lookup order.
package icons

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strings"
)

type associations struct {
	FileExtensions      map[string]string `json:"fileExtensions"`
	FileNames           map[string]string `json:"fileNames"`
	FolderNames         map[string]string `json:"folderNames"`
	FolderNamesExpanded map[string]string `json:"folderNamesExpanded"`
	LanguageIDs         map[string]string `json:"languageIds"`
}

type manifest struct {
	associations
	IconDefinitions map[string]struct {
		IconPath string `json:"iconPath"`
	} `json:"iconDefinitions"`
	File           string       `json:"file"`
	Folder         string       `json:"folder"`
	FolderExpanded string       `json:"folderExpanded"`
	Light          associations `json:"light"`
}

// Theme looks up icon names. Load it once and share it.
type Theme struct {
	m manifest
}

// Load reads the theme manifest at path, usually dist/material-icons.json.
func Load(path string) (*Theme, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &Theme{m: m}, nil
}

// File returns the icon name for a file called name.
func (t *Theme) File(name string, light bool) string {
	lower := strings.ToLower(name)
	sets := t.sets(light)
	for _, a := range sets {
		if icon, ok := a.FileNames[lower]; ok {
			return icon
		}
	}
	for ext := range extensions(lower) {
		for _, a := range sets {
			if icon, ok := a.FileExtensions[ext]; ok {
				return icon
			}
		}
	}
	if lang := language(lower); lang != "" {
		for _, a := range sets {
			if icon, ok := a.LanguageIDs[lang]; ok {
				return icon
			}
		}
	}
	return t.m.File
}

// Folder returns the icon name for a folder called name.
func (t *Theme) Folder(name string, expanded, light bool) string {
	lower := strings.ToLower(name)
	for _, a := range t.sets(light) {
		names := a.FolderNames
		if expanded {
			names = a.FolderNamesExpanded
		}
		if icon, ok := names[lower]; ok {
			return icon
		}
	}
	if expanded {
		return t.m.FolderExpanded
	}
	return t.m.Folder
}

// Image returns the base name of the icon's image file without its
// extension, or "" when the theme doesn't define icon.
func (t *Theme) Image(icon string) string {
	def, ok := t.m.IconDefinitions[icon]
	if !ok {
		return ""
	}
	return strings.TrimSuffix(path.Base(def.IconPath), path.Ext(def.IconPath))
}

func (t *Theme) sets(light bool) []associations {
	if light {
		return []associations{t.m.Light, t.m.associations}
	}
	return []associations{t.m.associations}
}

// extensions yields a name's extensions, longest first: "a.tftest.hcl" gives
// "tftest.hcl", then "hcl".
func extensions(name string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for i := range len(name) {
			if name[i] == '.' && !yield(name[i+1:]) {
				return
			}
		}
	}
}

func language(name string) string {
	if lang, ok := _languageByName[name]; ok {
		return lang
	}
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		return _languageByExtension[name[i+1:]]
	}
	return ""
}
