package forge

import (
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// detect picks the files that name the app among paths and reads its
// IDs from them with read: a giode.toml at the top, else the Xcode
// project nearest the top.
func detect(paths []string, read func(string) ([]byte, error)) (Detected, error) {
	var (
		toml     string
		projects []string
	)

	for _, p := range paths {
		switch {
		case p == "giode.toml":
			toml = p
		case strings.HasSuffix(p, ".xcodeproj/project.pbxproj") && !vendored(p):
			projects = append(projects, p)
		}
	}

	var d Detected

	if toml != "" {
		data, err := read(toml)
		if err != nil {
			return d, err
		}

		d = parseGiodeToml(data)
		if d.BundleID != "" {
			return d, nil
		}
	}

	if len(projects) == 0 {
		return d, nil
	}

	sort.Slice(projects, func(i, j int) bool {
		if di, dj := strings.Count(projects[i], "/"), strings.Count(projects[j], "/"); di != dj {
			return di < dj
		}

		return projects[i] < projects[j]
	})

	data, err := read(projects[0])
	if err != nil {
		return d, err
	}

	px := parsePbxproj(data)
	if px.Name == "" {
		px.Name = strings.TrimSuffix(path.Base(path.Dir(projects[0])), ".xcodeproj")
	}

	return px, nil
}

// vendored reports whether p is inside a dependency folder.
func vendored(p string) bool {
	for _, dir := range []string{"Pods/", "Carthage/", "node_modules/", ".build/", "SourcePackages/", "vendor/"} {
		if strings.HasPrefix(p, dir) || strings.Contains(p, "/"+dir) {
			return true
		}
	}

	return false
}

var (
	pbxBundle = regexp.MustCompile(`PRODUCT_BUNDLE_IDENTIFIER = "?([^";\s]+)"?;`)
	pbxTeam   = regexp.MustCompile(`DEVELOPMENT_TEAM = "?([A-Z0-9]{10})"?;`)
	tomlKey   = regexp.MustCompile(`(?m)^\s*(id|name)\s*=\s*"([^"]*)"`)
)

// isTestID reports whether id is a test target's, as in
// com.acme.app.tests or com.acme.appUITests, but not com.greatest.app.
func isTestID(id string) bool {
	last := strings.ToLower(id[strings.LastIndex(id, ".")+1:])
	return strings.HasSuffix(last, "tests") || strings.HasSuffix(last, "test")
}

// parsePbxproj takes the bundle ID most build settings use, leaving out
// test and extension targets' and unexpanded ones, and the team ID.
func parsePbxproj(data []byte) Detected {
	var d Detected

	counts := map[string]int{}

	for _, m := range pbxBundle.FindAllSubmatch(data, -1) {
		id := string(m[1])
		if strings.Contains(id, "$") || isTestID(id) {
			continue
		}

		counts[id]++
	}
	// The app's ID is usually the shortest: extensions add a suffix.
	for id, n := range counts {
		switch {
		case d.BundleID == "",
			len(id) < len(d.BundleID),
			len(id) == len(d.BundleID) && n > counts[d.BundleID],
			len(id) == len(d.BundleID) && n == counts[d.BundleID] && id < d.BundleID:
			d.BundleID = id
		}
	}

	teams := map[string]int{}
	for _, m := range pbxTeam.FindAllSubmatch(data, -1) {
		teams[string(m[1])]++
	}

	for t, n := range teams {
		if n > teams[d.TeamID] || (n == teams[d.TeamID] && t < d.TeamID) {
			d.TeamID = t
		}
	}

	return d
}

// parseGiodeToml reads the [app] table's id and name.
func parseGiodeToml(data []byte) Detected {
	var d Detected

	section := ""

	for line := range strings.SplitSeq(string(data), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") {
			section = strings.Trim(t, "[] ")
			continue
		}

		if section != "app" {
			continue
		}

		if m := tomlKey.FindStringSubmatch(t); m != nil {
			v, err := strconv.Unquote(`"` + m[2] + `"`)
			if err != nil {
				v = m[2]
			}

			if m[1] == "id" {
				d.BundleID = v
			} else {
				d.Name = v
			}
		}
	}

	return d
}
