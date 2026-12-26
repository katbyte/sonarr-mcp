package tools

import (
	"time"

	"github.com/katbyte/sonarr-mcp/sdk/sonarr"
)

// The records the audits read and keep for every series, with only what an audit looks at. A whole library is hundreds of thousands of episodes and
// files, and Sonarr's own form of each takes over twice the memory, most of it fields no audit reads.

// auditEpisode is an episode with only what the audits read of it.
type auditEpisode struct {
	AirDate        sonarr.Day           `json:"airDate,omitzero"`
	AirDateUtc     sonarr.Time          `json:"airDateUtc,omitzero"`
	EpisodeFileID  sonarr.EpisodeFileID `json:"episodeFileId,omitempty"`
	EpisodeNumber  int                  `json:"episodeNumber,omitempty"`
	HasFile        *bool                `json:"hasFile,omitempty"`
	ID             sonarr.EpisodeID     `json:"id,omitempty"`
	LastSearchTime sonarr.Time          `json:"lastSearchTime,omitzero"`
	Monitored      *bool                `json:"monitored,omitempty"`
	Runtime        int                  `json:"runtime,omitempty"`
	SeasonNumber   int                  `json:"seasonNumber,omitempty"`
}

// aired reports whether the episode has aired.
func (e *auditEpisode) aired(now time.Time) bool {
	return airedBy(e.AirDateUtc, e.AirDate, now)
}

// auditFile is an episode file with only what the audits read of it.
type auditFile struct {
	CustomFormatScore   int                  `json:"customFormatScore,omitempty"`
	ID                  sonarr.EpisodeFileID `json:"id,omitempty"`
	Languages           []sonarr.Language    `json:"languages,omitzero"`
	MediaInfo           *auditMedia          `json:"mediaInfo,omitempty"`
	Path                string               `json:"path,omitempty"`
	Quality             *sonarr.QualityModel `json:"quality,omitempty"`
	QualityCutoffNotMet *bool                `json:"qualityCutoffNotMet,omitempty"`
	SeasonNumber        int                  `json:"seasonNumber,omitempty"`
}

// auditMedia is what the audits read of what a file holds.
type auditMedia struct {
	AudioLanguages string `json:"audioLanguages,omitempty"`
	Resolution     string `json:"resolution,omitempty"`
	RunTime        string `json:"runTime,omitempty"`
}
