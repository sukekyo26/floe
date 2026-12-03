package icons

import "regexp"

// simpleIcons is Simple Icons: brands' logos, each a path of one colour, which a diagram paints in the brand's colour
// that the release's data gives, or a tone. The set is CC0, but some logos carry a licence of their own and each stays
// its owner's trademark, so floe does not ship it: each user fetches the zip of a release, which the page of tags
// links, the newest first.
// LIMIT: the first zip of the page is taken as the newest; a tag put later on an older version would be taken (Simple
// Icons mends no old version). Read the versions if that comes.
// LIMIT: a name is of a-z, 0-9 and _, as every slug of 16.39.0; a logo of another slug in a later release is passed
// over unseen. Widen simpleIconRe if Simple Icons comes to use one.
var simpleIcons = kit{
	name:  "simple-icons",
	title: "Simple Icons",
	page:  "https://github.com/simple-icons/simple-icons/tags",
	host:  "github.com",
	size:  "3MB",
	terms: false,
	packages: []pack{{
		what:   "the release's source zip",
		link:   regexp.MustCompile(`^https://github\.com/simple-icons/simple-icons/archive/refs/tags/\d+\.\d+\.\d+\.zip$`),
		iconOf: simpleIconOf,
	}},
	version:     regexp.MustCompile(`^(\d+\.\d+\.\d+)\.zip$`),
	builtin:     false,
	mono:        true,
	categorized: false,
	short:       map[string][]string{"k8s": {"kubernetes"}},
	brand: &brand{
		data:   regexp.MustCompile(`^simple-icons-\d+\.\d+\.\d+/data/simple-icons\.json$`),
		name:   "data/simple-icons.json",
		since:  "15.0.0",
		fileOf: simpleIconFile,
	},
}

// A name has no slash, so no entry of the zip can write outside the set's directory.
var simpleIconRe = regexp.MustCompile(`^simple-icons-(\d+\.\d+\.\d+)/icons/([a-z0-9_]+)\.svg$`)

func simpleIconOf(path string) (packed, bool) {
	if m := simpleIconRe.FindStringSubmatch(path); m != nil {
		return named(packed{version: m[1], name: "", category: "", dark: false}, "", m[2])
	}
	return packed{version: "", name: "", category: "", dark: false}, false
}

// simpleIconFile is the logo's file name in the zip, its slug as the data writes it (spring_creators), before named
// makes it the icon's name (spring-creators).
func simpleIconFile(path string) string {
	if m := simpleIconRe.FindStringSubmatch(path); m != nil {
		return m[2]
	}
	return ""
}
