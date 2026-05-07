package git

import "time"

type CommitInfo struct {
	Hash      string
	ShortHash string
	Subject   string
	Body      string
	Author    string
	Date      time.Time
}

type DiffResult struct {
	RawDiff      string
	FilesChanged []FileChange
}

type FileChange struct {
	Path       string
	Insertions int
	Deletions  int
}
