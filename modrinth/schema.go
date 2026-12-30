package modrinth

import "time"

type FileObject struct {
	Hashes struct {
		SHA1 string `json:"sha1"`
	} `json:"hashes"`
	Primary bool   `json:"primary"`
	URL     string `json:"url"`
}

type ProjectIDObject struct {
	ID string `json:"id"`
}

type VersionObject struct {
	DatePublished time.Time    `json:"date_published"`
	Files         []FileObject `json:"files"`
	GameVersions  []string     `json:"game_versions"`
	ID            string       `json:"id"`
	Loaders       []string     `json:"loaders"`
	ProjectID     string       `json:"project_id"`
}
