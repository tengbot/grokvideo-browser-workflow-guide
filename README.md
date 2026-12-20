# Grok Video Browser Workflow & Parameter Guide

Practical browser workflow documentation, resolution/duration parameter tables, and a zero-dependency HTTP readiness probe for [Grok Video Generator (No Login, No Card, No Sub)](https://grokvideo.app/), covering both text-to-video and single-photo animation in one lightweight web studio.

## Core Entry Points (All HTTP 200 · Zero `noindex`)

| Workflow | Entry Link | Key Spec & Use Case |
| --- | --- | --- |
| **Workspace Home** | [Grok Video Generator (No Login, No Card, No Sub)](https://grokvideo.app/) | 1 daily HD preview with no sign-in, plus watermark-free `480p` (up to `15s`) and `720p HD` (up to `12s`) output via Grok Imagine 1.5. |
| **Text-to-Video Studio** | [GrokVideo — Text-to-Video Prompt Studio](https://grokvideo.app/grok-video-generator) | Generate `4s–15s` native-audio MP4 clips directly from text prompts with 1K keyframe preview and upfront credit cost. |
| **Photo-to-Video Studio** | [GrokVideo — Photo-to-Video Animation Guide](https://grokvideo.app/grok-image-to-video) | Upload one reference photo, describe the camera and subject motion, and animate up to `15s` at `480p` or `720p` with price displayed before running. |

## Quick Factual Reference

Launch the studio directly at https://grokvideo.app/ — no sign-up · no credit card · one-time packs (no monthly subscription) starting from `$9.90`, with watermark-free exports on paid clips.

- **Single-site scope**: `grokvideo.app` only.
- **No app install**: Runs directly in modern desktop and mobile browsers (Chrome, Safari, Edge).
- **Daily preview**: 1 daily HD preview in eligible regions with zero account creation or card entry.
- **Pricing transparency**: Credit cost is shown before every render; one-time credit packs never expire and avoid monthly lock-in.

## Resolution, Duration & Aspect Ratio Reference

| Mode | Supported Duration | Resolution Tiers | Audio | Watermark on Paid Pack |
| --- | --- | --- | --- | --- |
| **Daily HD Preview** | Short preview clip | Preview tier | Included | Preview only |
| **Text to Video (`480p`)** | `4s – 15s` | `480p` fast drafts | Native audio | None (watermark-free) |
| **Text to Video (`720p HD`)** | `4s – 12s` | `720p` HD export | Native audio | None (watermark-free) |
| **Image to Video (`480p` / `720p`)** | Up to `15s` (`480p`) / `12s` (`720p`) | Matches source ratio | Optional native cue | None (watermark-free) |

## Prompt Hygiene & Troubleshooting Checklist

### 1. Fixing Frozen Start Frames in Image-to-Video
- Avoid vague prompts like `"make it move"`. Name **both** the camera path (`slow push-in`, `gentle arc left`) and the foreground motion (`shoulders lifting with breath`, `steam rising from cup`).
- Keep motion intensity realistic for the clip duration — packing 3 camera cuts into a `4s` clip stalls frame interpolation.

### 2. Reducing Face Drift & Subject Warping
- Use a crisp, front-lit reference photo uploaded to [Grok Image to Video (No Login, No Card, No Sub)](https://grokvideo.app/grok-image-to-video) rather than a heavily cropped screenshot.
- Match the source photo orientation to your desired output ratio to avoid aggressive reframing.

### 3. Structuring Text-to-Video Prompts
Use a 4-part prompt block inside [GrokVideo — Text-to-Video Generator](https://grokvideo.app/grok-video-generator):
1. **Framing & Lens**: `Medium close-up, 35mm shallow depth of field`
2. **Subject & Action**: `Barista pours rosetta latte art into a ceramic mug`
3. **Lighting & Texture**: `Warm morning window light, rising micro-foam steam`
4. **Audio Cue**: `Quiet cafe hum, soft ceramic clink, gentle milk pour`

### 4. Note on Retired URLs
- Only active `HTTP 200` canonical URLs are probed below; legacy slug `/grok-image-to-video-free` returns `404` and has been replaced by the canonical `/grok-image-to-video` studio page.

## Diagnostic CLI (`check_grokvideo_endpoints.py`)

Zero-dependency Python 3 stdlib script (`$0` API cost, no cookies) verifying HTTP `200`, latency, `X-Robots-Tag`, `<meta name="robots">`, and `<title>` across all three canonical `grokvideo.app` pages.

```bash
python3 check_grokvideo_endpoints.py
python3 check_grokvideo_endpoints.py --json
```

## License

MIT License — see [LICENSE](LICENSE).
