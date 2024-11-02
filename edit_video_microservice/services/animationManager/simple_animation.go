package animationManager

import (
	"bytes"
	"edit_video_microservice/services/textManager"
	"fmt"
	"image/color"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/image/font"
)

// Basic structures
type Point struct {
	X, Y int
}

type Rectangle struct {
	TopLeft     Point
	BottomRight Point
	Color       color.RGBA
	Padding     int
	BorderWidth int
	BorderColor color.RGBA
	Opacity     uint8
}

type FontOptions struct {
	Size        float64
	Color       color.RGBA
	Family      string
	Orientation string // "ltr", "rtl", "center"
	LineSpacing float64
	WordSpacing float64
	Bold        bool
	Italic      bool
	Underline   bool
	StrikeOut   bool
	BorderSize  float64
	BorderColor color.RGBA
	ShadowSize  float64
	ShadowColor color.RGBA
}

// Animation types and interfaces
type AnimationType string

const (
	TextReveal AnimationType = "text-reveal"
	FadeIn     AnimationType = "fade-in"
	Bounce     AnimationType = "bounce"
	Typewriter AnimationType = "typewriter"
	Glitch     AnimationType = "glitch"
)

type Animation interface {
	GenerateASS(segment textManager.LineSegment, config AnimationConfig) string
	GetDefaultConfig() AnimationConfig
}

type AnimationConfig struct {
	Frame       Rectangle
	Font        FontOptions
	StartTime   float64
	EndTime     float64
	LineHeight  float64
	LineSpacing float64
	WordSpacing float64

	// Animation specific configurations
	TextRevealConfig *TextRevealConfig
	FadeConfig       *FadeConfig
	BounceConfig     *BounceConfig
	TypewriterConfig *TypewriterConfig
	GlitchConfig     *GlitchConfig
	Animation        Animation
}

// Specific animation configurations
type TextRevealConfig struct {
	BoxColor    color.RGBA
	BoxOpacity  uint8
	RevealSpeed float64
	Direction   string // "ltr", "rtl", "ttb", "btt"
	BlurAmount  float64
	GlowColor   color.RGBA
	GlowSize    float64
}

type FadeConfig struct {
	FadeInDuration  float64
	FadeOutDuration float64
	InitialOpacity  uint8
	FinalOpacity    uint8
}

type BounceConfig struct {
	Amplitude   float64
	Frequency   float64
	DecayFactor float64
	BounceCount int
}

type TypewriterConfig struct {
	CharacterDelay float64
	CursorColor    color.RGBA
	ShowCursor     bool
	CursorStyle    string // "block", "underscore", "vertical"
}

type GlitchConfig struct {
	Intensity   float64
	GlitchSpeed float64
	ColorShift  bool
	NoiseAmount float64
}

// Animation implementations
type TextRevealAnimation struct {
	Config TextRevealConfig
}

// GetDefaultConfig implements Animation.
func (tra *TextRevealAnimation) GetDefaultConfig() AnimationConfig {
	panic("unimplemented")
}

type FadeAnimation struct {
	Config FadeConfig
}

// GenerateASS implements Animation.
func (f *FadeAnimation) GenerateASS(segment textManager.LineSegment, config AnimationConfig) string {
	panic("unimplemented")
}

// GetDefaultConfig implements Animation.
func (f *FadeAnimation) GetDefaultConfig() AnimationConfig {
	panic("unimplemented")
}

type BounceAnimation struct {
	Config BounceConfig
}

// GenerateASS implements Animation.
func (b *BounceAnimation) GenerateASS(segment textManager.LineSegment, config AnimationConfig) string {
	panic("unimplemented")
}

// GetDefaultConfig implements Animation.
func (b *BounceAnimation) GetDefaultConfig() AnimationConfig {
	panic("unimplemented")
}

type TypewriterAnimation struct {
	Config TypewriterConfig
}

// GenerateASS implements Animation.
func (t *TypewriterAnimation) GenerateASS(segment textManager.LineSegment, config AnimationConfig) string {
	panic("unimplemented")
}

// GetDefaultConfig implements Animation.
func (t *TypewriterAnimation) GetDefaultConfig() AnimationConfig {
	panic("unimplemented")
}

type GlitchAnimation struct {
	Config GlitchConfig
}

// GenerateASS implements Animation.
func (g *GlitchAnimation) GenerateASS(segment textManager.LineSegment, config AnimationConfig) string {
	panic("unimplemented")
}

// GetDefaultConfig implements Animation.
func (g *GlitchAnimation) GetDefaultConfig() AnimationConfig {
	panic("unimplemented")
}

// Main manager structure
type AnimationManagerInterface interface {
	AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textManager.LineSegment, face font.Face) error
	UpdateAnimationConfig(config AnimationConfig) error
	GetCurrentConfig() AnimationConfig
	GenerateASS(segment textManager.LineSegment, config AnimationConfig) string
}

type animationManager struct {
	Frame     Rectangle
	Font      FontOptions
	Animation Animation
	Config    AnimationConfig
}

// GenerateASS implements AnimationManagerInterface.
func (am *animationManager) GenerateASS(segment textManager.LineSegment, config AnimationConfig) string {
	panic("unimplemented")
}

// NewAnimationManager constructor with proper initialization
func NewAnimationManager(frame Rectangle, fontOption FontOptions, animType AnimationType) AnimationManagerInterface {
	config := AnimationConfig{
		Frame:       frame,
		Font:        fontOption,
		LineSpacing: 1.2,
		WordSpacing: 0.2,
		TextRevealConfig: &TextRevealConfig{
			BoxColor:    color.RGBA{0, 0, 0, 255},
			BoxOpacity:  192,
			RevealSpeed: 0.1,
			Direction:   "ltr",
			BlurAmount:  2.0,
			GlowColor:   color.RGBA{255, 255, 255, 128},
			GlowSize:    2.0,
		},
	}

	var animation Animation
	switch animType {
	case TextReveal:
		animation = &TextRevealAnimation{
			Config: *config.TextRevealConfig,
		}
		// Add other animation types here
	case FadeIn:
		animation = &FadeAnimation{
			Config: *config.FadeConfig,
		}
	case Bounce:
		animation = &BounceAnimation{
			Config: *config.BounceConfig,
		}
	case Typewriter:
		animation = &TypewriterAnimation{
			Config: *config.TypewriterConfig,
		}
	case Glitch:
		animation = &GlitchAnimation{
			Config: *config.GlitchConfig,
		}
	default:
		animation = &TextRevealAnimation{
			Config: *config.TextRevealConfig,
		}
	}

	return &animationManager{
		Frame:     frame,
		Font:      fontOption,
		Animation: animation,
		Config:    config,
	}
}

// Implementation methods
func (am *animationManager) UpdateAnimationConfig(config AnimationConfig) error {
	am.Config = config
	return nil
}

func (am *animationManager) GetCurrentConfig() AnimationConfig {
	return am.Config
}

// GenerateASSScript generates the complete ASS subtitle file
func (am *animationManager) generateASSScript(segments []textManager.LineSegment) string {
	var sb strings.Builder

	// Write ASS header
	sb.WriteString(fmt.Sprintf(`[Script Info]
ScriptType: v4.00+
PlayResX: 1920
PlayResY: 1080
WrapStyle: 1

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding
Style: Default,%s,%f,&H%02x%02x%02x%02x,&H000000FF,&H00000000,&H00000000,0,0,0,0,100,100,%f,0,1,2,2,%d,0,0,0,1

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
`,
		am.Font.Family,
		am.Font.Size,
		am.Font.Color.A,
		am.Font.Color.B,
		am.Font.Color.G,
		am.Font.Color.R,
		am.Font.WordSpacing,
		getAlignmentValue(am.Font.Orientation)))

	// Generate animations for each segment
	for _, segment := range segments {
		am.Config.StartTime = float64(segment.StartTime) / 1000
		am.Config.EndTime = float64(segment.EndTime) / 1000
		sb.WriteString(am.Animation.GenerateASS(segment, am.Config))
	}

	return sb.String()
}

// TextRevealAnimation implementation
func (tra *TextRevealAnimation) GenerateASS(segment textManager.LineSegment, config AnimationConfig) string {
	var sb strings.Builder

	// // Convert milliseconds to seconds for ASS format
	// startTime := float64(segment.StartTime) / 1000
	// endTime := float64(segment.EndTime) / 1000

	// Calculate maximum line width for proper positioning
	maxLineWidth := 0
	for _, width := range segment.LinesWidth {
		if width > maxLineWidth {
			maxLineWidth = width
		}
	}

	// Calculate initial X position based on orientation and maxLineWidth
	getInitialX := func(lineWidth int) int {
		switch config.Font.Orientation {
		case "rtl":
			return config.Frame.BottomRight.X - lineWidth
		case "center":
			return config.Frame.TopLeft.X + (config.Frame.BottomRight.X-config.Frame.TopLeft.X-lineWidth)/2
		default: // "ltr"
			return config.Frame.TopLeft.X
		}
	}

	// Generate animations for each line
	for lineIdx, line := range segment.Lines {
		// Calculate Y position for the current line
		yPos := config.Frame.TopLeft.Y + (lineIdx * int(config.LineHeight+config.LineSpacing))

		// Get initial X position for this line
		currentX := getInitialX(segment.LinesWidth[lineIdx])

		// Generate animations for each token in the line
		for _, token := range line {
			// Convert token timing to seconds
			tokenStart := float64(token.StartTime) / 1000
			tokenEnd := float64(token.EndTime) / 1000

			// Escape special characters in the text
			escapedText := strings.ReplaceAll(token.Text, "\\", "\\\\")
			escapedText = strings.ReplaceAll(escapedText, "{", "\\{")
			escapedText = strings.ReplaceAll(escapedText, "}", "\\}")

			// Calculate reveal timing
			revealDuration := tra.Config.RevealSpeed * float64(token.Width)
			revealStart := tokenStart
			revealEnd := tokenStart + revealDuration

			// Background rectangle with reveal animation
			sb.WriteString(fmt.Sprintf("Dialogue: 0,%s,%s,Default,,0,0,0,,{\\pos(%d,%d)\\an7\\t(%d,%d,\\clip(%d,%d,%d,%d))\\blur0.6}{\\p1}m 0 0 l %d 0 %d %d 0 %d{\\p0}{\\c&H%02x%02x%02x&}{\\alpha&H%02x&}\n",
				formatTime(tokenStart),
				formatTime(tokenEnd),
				currentX,
				yPos,
				int((revealStart-tokenStart)*1000), // Reveal start time relative to token start
				int((revealEnd-tokenStart)*1000),   // Reveal end time relative to token start
				currentX,
				yPos-int(config.LineHeight*0.2),
				currentX+token.Width,
				yPos+int(config.LineHeight*1.2),
				token.Width,
				token.Width,
				int(config.LineHeight*1.4),
				int(config.LineHeight*1.4),
				tra.Config.BoxColor.R,
				tra.Config.BoxColor.G,
				tra.Config.BoxColor.B,
				tra.Config.BoxOpacity,
			))

			// Text with optional effects
			sb.WriteString(fmt.Sprintf("Dialogue: 1,%s,%s,Default,,0,0,0,,{\\pos(%d,%d)\\an7\\blur0.5\\bord1}%s\n",
				formatTime(tokenStart),
				formatTime(tokenEnd),
				currentX,
				yPos,
				escapedText,
			))

			// Update X position for next token
			currentX += token.Width + int(config.WordSpacing)
		}
	}

	return sb.String()
}

// Modified AddSubtitlesToVideo method
func (am *animationManager) AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textManager.LineSegment, face font.Face) error {
	if am.Animation == nil {
		return fmt.Errorf("animation not initialized")
	}

	// Create temp directory if it doesn't exist
	tempDir := filepath.Dir(outputVideo)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("error creating temp directory: %v", err)
	}

	// Generate ASS file path
	assFile := filepath.Join(tempDir, "subtitles.ass")

	// Update config with current values
	am.Config.LineHeight = float64(textManager.GetLineHeight(face))
	am.Config.LineSpacing = float64(textManager.GetLineSpacing(face))
	am.Config.WordSpacing = am.Font.WordSpacing

	// Generate ASS content
	var sb strings.Builder

	// Write ASS header
	sb.WriteString(fmt.Sprintf(`[Script Info]
ScriptType: v4.00+
PlayResX: 1920
PlayResY: 1080
WrapStyle: 1
ScaledBorderAndShadow: yes
YCbCr Matrix: TV.601

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding
Style: Default,%s,%f,&H%02x%02x%02x%02x,&H000000FF,&H00000000,&H00000000,%d,%d,0,0,100,100,%f,0,1,2,2,%d,10,10,10,1

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
`,
		am.Font.Family,
		am.Font.Size,
		am.Font.Color.A,
		am.Font.Color.B,
		am.Font.Color.G,
		am.Font.Color.R,
		boolToInt(am.Font.Bold),
		boolToInt(am.Font.Italic),
		am.Font.WordSpacing,
		getAlignmentValue(am.Font.Orientation)))

	// Generate animations for each segment
	for _, segment := range segments {
		sb.WriteString(am.Animation.GenerateASS(segment, am.Config))
	}

	// Write ASS file
	if err := os.WriteFile(assFile, []byte(sb.String()), 0644); err != nil {
		return fmt.Errorf("error writing ASS file: %v", err)
	}

	// FFmpeg command with improved options
	cmd := exec.Command("ffmpeg",
		"-i", inputVideo,
		"-vf", fmt.Sprintf("ass='%s'", assFile),
		"-c:v", "libx264",
		"-preset", "medium",
		"-crf", "23",
		"-c:a", "copy",
		"-movflags", "+faststart",
		"-y",
		outputVideo,
	)

	// Capture command output
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Run FFmpeg
	if err := cmd.Run(); err != nil {
		log.Printf("FFmpeg error output:\n%s", stderr.String())
		return fmt.Errorf("error rendering video: %v", err)
	}

	// Clean up
	os.Remove(assFile)

	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Helper functions
func formatTime(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	centisecs := int((seconds - float64(int(seconds))) * 100)
	return fmt.Sprintf("%d:%02d:%02d.%02d", hours, minutes, secs, centisecs)
}

func getAlignmentValue(orientation string) int {
	switch orientation {
	case "ltr":
		return 7 // Top-left
	case "rtl":
		return 9 // Top-right
	case "center":
		return 8 // Top-center
	default:
		return 7
	}
}
