// Package promptspec builds structured JSON prompts and duration presets
// for short browser-based AI image-to-video and text-to-video clips on
// https://grokvideo.app/.
package promptspec

import (
	"encoding/json"
	"errors"
	"strings"
)

// ClipPreset represents a reusable short-form motion preset.
type ClipPreset struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	AspectRatio string `json:"aspect_ratio"`
	Resolution  string `json:"resolution"`
	DurationSec int    `json:"duration_sec"`
	CameraMove  string `json:"camera_move"`
	Description string `json:"description"`
}

// PromptRequest describes a validated image-to-video or text-to-video prompt config.
type PromptRequest struct {
	Mode        string `json:"mode"` // "image-to-video" or "text-to-video"
	Subject     string `json:"subject"`
	Motion      string `json:"motion"`
	Style       string `json:"style"`
	AspectRatio string `json:"aspect_ratio"`
	Resolution  string `json:"resolution"`
	DurationSec int    `json:"duration_sec"`
}

// BuiltinPresets returns ready-to-use presets for product demos and social clips.
func BuiltinPresets() []ClipPreset {
	return []ClipPreset{
		{
			ID:          "product-demo-16x9",
			Label:       "Product Demo (Landscape)",
			AspectRatio: "16:9",
			Resolution:  "720p",
			DurationSec: 12,
			CameraMove:  "slow dolly push-in",
			Description: "Clean studio orbit and gentle push-in suited for SaaS or hardware launch previews.",
		},
		{
			ID:          "social-vertical-9x16",
			Label:       "Social Motion Clip (Vertical)",
			AspectRatio: "9:16",
			Resolution:  "720p",
			DurationSec: 10,
			CameraMove:  "subtle handheld drift",
			Description: "Vertical framing tailored for short-form reels and story motion loops.",
		},
		{
			ID:          "loop-draft-480p",
			Label:       "Fast Draft (15s 480p)",
			AspectRatio: "1:1",
			Resolution:  "480p",
			DurationSec: 15,
			CameraMove:  "steady parallax pan",
			Description: "Extended 15-second 480p draft for quick composition checks before HD export.",
		},
	}
}

// Validate checks bounds for resolution and clip duration.
func (r PromptRequest) Validate() error {
	if r.Mode != "image-to-video" && r.Mode != "text-to-video" {
		return errors.New("mode must be image-to-video or text-to-video")
	}
	if strings.TrimSpace(r.Subject) == "" {
		return errors.New("subject is required")
	}
	switch r.Resolution {
	case "480p":
		if r.DurationSec < 1 || r.DurationSec > 15 {
			return errors.New("480p duration must be between 1 and 15 seconds")
		}
	case "720p":
		if r.DurationSec < 1 || r.DurationSec > 12 {
			return errors.New("720p duration must be between 1 and 12 seconds")
		}
	default:
		return errors.New("resolution must be 480p or 720p")
	}
	return nil
}

// RenderPrompt formats the request into a concise single-line motion prompt.
func (r PromptRequest) RenderPrompt() (string, error) {
	if err := r.Validate(); err != nil {
		return "", err
	}
	parts := []string{strings.TrimSpace(r.Subject)}
	if m := strings.TrimSpace(r.Motion); m != "" {
		parts = append(parts, m)
	}
	if s := strings.TrimSpace(r.Style); s != "" {
		parts = append(parts, s)
	}
	return strings.Join(parts, ", "), nil
}

// ToJSON serializes the validated request with indentation.
func (r PromptRequest) ToJSON() (string, error) {
	if err := r.Validate(); err != nil {
		return "", err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
