// Package seedmusicaiorg exposes metadata for seedmusicai.org.
package seedmusicaiorg

// SiteInfo describes the public website and local publishing paths.
type SiteInfo struct {
	Name            string
	Domain          string
	Homepage        string
	Documentation   string
	Package         string
	Repository      string
	LocalRepository string
	ContentPath     string
	AppPath         string
	Focus           string
}

const (
	Name            = "SeedMusic AI"
	Domain          = "seedmusicai.org"
	Homepage        = "https://seedmusicai.org"
	Documentation   = "https://seedmusicai.org/docs"
	Package         = "seedmusicai-org"
	Repository      = "https://github.com/youram470-art/seedmusicai-org-go"
	LocalRepository = "/Users/mac/Documents/code/seedmusic"
	ContentPath     = "content/blog"
	AppPath         = "src/app"
	Focus           = "AI music generation, lyrics-to-song creation, voice cloning, and melody editing workflows"
)

// Hello returns a small installation check string.
func Hello() string {
	return "hello from seedmusicai.org"
}

// GetSiteInfo returns metadata for seedmusicai.org.
func GetSiteInfo() SiteInfo {
	return SiteInfo{
		Name:            Name,
		Domain:          Domain,
		Homepage:        Homepage,
		Documentation:   Documentation,
		Package:         Package,
		Repository:      Repository,
		LocalRepository: LocalRepository,
		ContentPath:     ContentPath,
		AppPath:         AppPath,
		Focus:           Focus,
	}
}
