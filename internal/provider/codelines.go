package provider

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type CodeSnippet struct {
	SourceURL string
	Path      string
	Content   string
	WholeFile []byte
	Spoiler   bool
}

type lineLink struct {
	source  string
	raw     string
	path    string
	start   uint64
	end     uint64
	spoiler bool
}

var (
	lineURL       = regexp.MustCompile(`(?i)https?://[^\s<>|#]+(?:#L(\d+)(?:-L?(\d+))?)?`)
	githubFile    = regexp.MustCompile(`^(/[^/]+/[^/]+)/blob/([^/]+)/(.+)$`)
	gitlabFile    = regexp.MustCompile(`^(/(?:[^/]+/)+?[^/]+/-)/blob/([^/]+)/(.+)$`)
	giteaFile     = regexp.MustCompile(`^(/(?:[^/]+/)+?[^/]+)/src/((?:branch|tag|commit)/[^/]+)/(.+)$`)
	spoilerMarker = regexp.MustCompile(`\|\|`)
)

func rawFile(u *url.URL) (raw, path string) {
	github := strings.EqualFold(u.Hostname(), "github.com")
	encoded := u.EscapedPath()
	var match []string
	if github {
		match = githubFile.FindStringSubmatch(encoded)
	} else {
		match = gitlabFile.FindStringSubmatch(encoded)
		if match == nil {
			match = giteaFile.FindStringSubmatch(encoded)
		}
	}

	if match == nil {
		return "", ""
	}

	repo, ref, file := match[1], match[2], match[3]
	path, err := url.PathUnescape(file)
	if err != nil || !utf8.ValidString(path) || strings.ContainsAny(path, "\r\n\x00") {
		return "", ""
	}

	if github {
		ref = strings.ReplaceAll(ref, "%2F", "/")
		ref = strings.ReplaceAll(ref, "%2f", "/")
		return "https://raw.githubusercontent.com" + repo + "/" + ref + "/" + file, path
	}

	raw = u.Scheme + "://" + u.Host + repo + "/raw/" + ref + "/" + file
	refType := u.Query().Get("ref_type")
	if strings.HasSuffix(repo, "/-") && (refType == "heads" || refType == "tags") {
		raw += "?ref_type=" + refType
	}

	return raw, path
}

func inSpoiler(input string, pos int) bool {
	start := -1
	for _, marker := range spoilerMarker.FindAllStringIndex(input, -1) {
		i := marker[0]
		if i > 0 && input[i-1] == '\\' {
			continue
		}

		if start == -1 {
			start = i
		} else if start < pos && pos < i {
			return true
		} else {
			start = -1
		}
	}

	return false
}

func findLineLinks(input string, allowFiles bool) []lineLink {
	var links []lineLink
	seen := make(map[string]bool)
	for _, match := range lineURL.FindAllStringSubmatchIndex(input, -1) {
		pos := match[0]
		if pos > 0 && input[pos-1] == '<' {
			continue
		}

		u, err := url.Parse(input[pos:match[1]])
		if err != nil || u.Hostname() == "" || u.User != nil {
			continue
		}

		var start, end uint64
		if match[2] < 0 {
			if !allowFiles || strings.HasPrefix(input[match[1]:], "#") {
				continue
			}
		} else {
			start, err = strconv.ParseUint(input[match[2]:match[3]], 10, 53)
			if err != nil || start < 1 {
				continue
			}

			end = start
			if match[4] >= 0 {
				end, err = strconv.ParseUint(input[match[4]:match[5]], 10, 53)
				if err != nil || end < start {
					continue
				}
			}
		}

		raw, path := rawFile(u)
		if raw == "" {
			continue
		}

		key := fmt.Sprintf("%s#L%d-L%d", raw, start, end)
		if seen[key] {
			continue
		}

		seen[key] = true
		links = append(links, lineLink{
			source:  u.String(),
			raw:     raw,
			path:    path,
			start:   start,
			end:     end,
			spoiler: inSpoiler(input, pos),
		})
		if len(links) == 3 {
			break
		}
	}

	return links
}

func (c *Client) resolveLineLink(ctx context.Context, link lineLink) CodeSnippet {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link.raw, nil)
	if err != nil {
		return CodeSnippet{}
	}
	req.Header.Set("User-Agent", "Venbot")

	data, resp, err := c.fetch(publicHTTP, req, 1<<20)
	if err != nil || resp.StatusCode != http.StatusOK {
		return CodeSnippet{}
	}

	kind := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.HasPrefix(kind, "text/html") || bytes.IndexByte(data, 0) >= 0 {
		return CodeSnippet{}
	}

	result := CodeSnippet{
		SourceURL: link.source,
		Path:      link.path,
		Spoiler:   link.spoiler,
	}
	if link.start == 0 {
		result.WholeFile = data
		return result
	}

	var content strings.Builder
	var number uint64
	for line := range bytes.Lines(data) {
		number++
		if number < link.start {
			continue
		}

		content.Write(line)
		if number == link.end {
			break
		}
	}

	if number < link.start {
		return CodeSnippet{}
	}

	text := strings.ReplaceAll(content.String(), "\r\n", "\n")
	result.Content = strings.TrimSuffix(text, "\n")
	return result
}

func (c *Client) CodeLines(ctx context.Context, input string, allowFiles bool) []CodeSnippet {
	links := findLineLinks(input, allowFiles)
	if len(links) == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	results := make([]CodeSnippet, len(links))
	var tasks sync.WaitGroup
	for i, link := range links {
		tasks.Go(func() {
			results[i] = c.resolveLineLink(ctx, link)
		})
	}
	tasks.Wait()

	return slices.DeleteFunc(results, func(result CodeSnippet) bool {
		return result.Path == ""
	})
}
