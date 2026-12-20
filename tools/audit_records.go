package tools

import "github.com/katbyte/sonarr-mcp/sdk/sonarr"

// The records the audits read for every series, with only what an audit looks at. A whole library is hundreds of thousands of episodes and files,
// and an episode's summary alone is half of what Sonarr sends for it, so reading the rest leaves most of the memory an audit held unused.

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

func (e *auditEpisode) record() sonarr.EpisodeResource {
	return sonarr.EpisodeResource{
		AirDate: e.AirDate, AirDateUtc: e.AirDateUtc, EpisodeFileId: e.EpisodeFileID, EpisodeNumber: e.EpisodeNumber, HasFile: e.HasFile, Id: e.ID,
		LastSearchTime: e.LastSearchTime, Monitored: e.Monitored, Runtime: e.Runtime, SeasonNumber: e.SeasonNumber,
	}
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

func (f *auditFile) record() sonarr.EpisodeFileResource {
	out := sonarr.EpisodeFileResource{
		CustomFormatScore: f.CustomFormatScore, Id: f.ID, Languages: f.Languages, Path: f.Path, Quality: f.Quality, QualityCutoffNotMet: f.QualityCutoffNotMet,
		SeasonNumber: f.SeasonNumber,
	}
	if m := f.MediaInfo; m != nil {
		out.MediaInfo = &sonarr.MediaInfoResource{AudioLanguages: m.AudioLanguages, Resolution: m.Resolution, RunTime: m.RunTime}
	}

	return out
}
