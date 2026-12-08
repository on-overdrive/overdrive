// Package dictation turns speech into text on this computer, with a Whisper
// model the user downloads and the whisper.cpp program.
package dictation

// Model is a Whisper model that can be downloaded.
type Model struct {
	Identifier  string `json:"identifier"`
	Label       string `json:"label"`
	Description string `json:"description"`
	// Size is the size of the download, in bytes, as announced.
	Size      int64 `json:"size"`
	Installed bool  `json:"installed"`
}

// Status is what dictation needs and has.
type Status struct {
	// Executable is the whisper.cpp program found, empty when it is missing.
	Executable string `json:"executable"`
	// Installer tells how the application can install whisper.cpp here:
	// InstallerHomebrew, InstallerDownload, or empty when the user has to.
	Installer string `json:"installer"`
	// Install is the installation of whisper.cpp, if one was started.
	Install *InstallProgress `json:"install"`
	Models  []Model          `json:"models"`
	// Download is the model being downloaded, if any.
	Download *DownloadProgress `json:"download"`
}

// DownloadProgress tells how far the download of a model is.
type DownloadProgress struct {
	Model string `json:"model"`
	// Received and Total are in bytes; Total is zero when unknown.
	Received int64 `json:"received"`
	Total    int64 `json:"total"`
	// Done is set once the download ended; Failure tells why it did not finish.
	Done    bool   `json:"done"`
	Failure string `json:"failure"`
}

// DownloadProgressEvent is published while a model downloads.
const DownloadProgressEvent = "dictation:download-progress"

// catalog lists the models offered, from the fastest to the most accurate.
// They all understand many languages.
var catalog = []Model{
	{Identifier: "tiny", Label: "Tiny", Description: "Fastest, rough on accents and jargon.", Size: 77_691_713},
	{Identifier: "base", Label: "Base", Description: "Fast and good for clear speech.", Size: 147_951_465},
	{Identifier: "small", Label: "Small", Description: "Slower, much more accurate.", Size: 487_601_967},
	{Identifier: "large-v3-turbo-q5_0", Label: "Large turbo", Description: "The most accurate; wants a recent computer.", Size: 574_041_195},
}

// executableNames are the names whisper.cpp's program goes by, the current
// one first.
var executableNames = []string{"whisper-cli", "whisper-cpp", "whisper.cpp"}

// modelAddress is where whisper.cpp publishes its models.
const modelAddress = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-%s.bin"
