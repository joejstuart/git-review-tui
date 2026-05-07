package git

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func run(repoPath string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", repoPath}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), string(ee.Stderr))
		}
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func GetCurrentBranch(repoPath string) (string, error) {
	return run(repoPath, "branch", "--show-current")
}

func GetMergeBase(repoPath, baseBranch string) (string, error) {
	return run(repoPath, "merge-base", baseBranch, "HEAD")
}

func GetBranchCommits(repoPath, baseBranch string) ([]CommitInfo, error) {
	sep := "---COMMIT-SEP---"
	format := strings.Join([]string{"%H", "%h", "%s", "%b", "%an", "%aI"}, "%n")
	out, err := run(repoPath, "log", "--reverse", "--first-parent", "--no-merges", "--format="+sep+"%n"+format, baseBranch+"..HEAD")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}

	chunks := strings.Split(out, sep+"\n")
	var commits []CommitInfo
	for _, chunk := range chunks {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		lines := strings.SplitN(chunk, "\n", 6)
		if len(lines) < 6 {
			for len(lines) < 6 {
				lines = append(lines, "")
			}
		}
		t, _ := time.Parse(time.RFC3339, lines[5])
		commits = append(commits, CommitInfo{
			Hash:      lines[0],
			ShortHash: lines[1],
			Subject:   lines[2],
			Body:      strings.TrimSpace(lines[3]),
			Author:    lines[4],
			Date:      t,
		})
	}
	return commits, nil
}

func GetCommitDiff(repoPath, commitHash string) (DiffResult, error) {
	diff, err := run(repoPath, "show", commitHash, "--format=", "--patch")
	if err != nil {
		return DiffResult{}, err
	}

	stat, err := run(repoPath, "show", commitHash, "--format=", "--numstat")
	if err != nil {
		return DiffResult{RawDiff: diff}, nil
	}

	var files []FileChange
	for _, line := range strings.Split(stat, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		ins, _ := strconv.Atoi(parts[0])
		del, _ := strconv.Atoi(parts[1])
		files = append(files, FileChange{
			Path:       parts[2],
			Insertions: ins,
			Deletions:  del,
		})
	}

	return DiffResult{RawDiff: diff, FilesChanged: files}, nil
}
