package promptspec

import "testing"

func TestValidateAndRender(t *testing.T) {
	req := PromptRequest{
		Mode:        "image-to-video",
		Subject:     "minimalist espresso cup on dark oak table",
		Motion:      "rising steam with slow dolly-in camera",
		Style:       "soft morning light, crisp depth of field",
		AspectRatio: "16:9",
		Resolution:  "720p",
		DurationSec: 12,
	}
	out, err := req.RenderPrompt()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out == "" {
		t.Fatal("expected non-empty prompt")
	}
}

func TestDurationLimits(t *testing.T) {
	bad := PromptRequest{
		Mode:        "text-to-video",
		Subject:     "product launch splash",
		Resolution:  "720p",
		DurationSec: 15,
	}
	if err := bad.Validate(); err == nil {
		t.Fatal("expected error for 720p duration > 12s")
	}
	ok480 := bad
	ok480.Resolution = "480p"
	if err := ok480.Validate(); err != nil {
		t.Fatalf("expected valid 480p 15s request, got %v", err)
	}
}

func TestPresetsNonEmpty(t *testing.T) {
	if len(BuiltinPresets()) < 3 {
		t.Fatal("expected at least 3 built-in presets")
	}
}
