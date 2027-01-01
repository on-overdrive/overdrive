package workflows

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

const (
	maximumScreenshotSize    = 10 * 1024 * 1024
	screenshotNameLength     = 8
	screenshotDirectoryMode  = 0o700
	screenshotFileMode       = 0o600
	maximumScreenshotsOfCase = 10
)

// screenshotExtensions are the images agents can open, by media type.
var screenshotExtensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// TestScreenshot is an image the user adds to a case, in base64.
type TestScreenshot struct {
	Data      string `json:"data"`
	MediaType string `json:"mediaType"`
}

// pathOf is where a screenshot is, for the agent to open it.
func (tests *TestService) pathOf(taskID string, name string) string {
	return filepath.Join(tests.directory, filepath.Base(taskID), name)
}

// AddScreenshot adds an image to a case. It stays until the user removes it or
// the task is deleted.
func (tests *TestService) AddScreenshot(taskID string, caseID int, screenshot TestScreenshot) error {
	extension, supported := screenshotExtensions[screenshot.MediaType]
	if !supported {
		return invalid("only PNG, JPEG, GIF and WebP images can be added")
	}
	content, err := base64.StdEncoding.DecodeString(screenshot.Data)
	if err != nil || len(content) == 0 {
		return invalid("the image could not be read")
	}
	if len(content) > maximumScreenshotSize {
		return invalid("the image is too large")
	}
	return tests.change(taskID, func(list *TestList) error {
		each, err := list.find(caseID)
		if err != nil {
			return err
		}
		if len(each.Screenshots) >= maximumScreenshotsOfCase {
			return invalid("this case has enough images already")
		}
		identifier := make([]byte, screenshotNameLength)
		if _, err := rand.Read(identifier); err != nil {
			return fmt.Errorf("naming the screenshot: %w", err)
		}
		name := hex.EncodeToString(identifier) + extension
		path := tests.pathOf(taskID, name)
		if err := os.MkdirAll(filepath.Dir(path), screenshotDirectoryMode); err != nil {
			return fmt.Errorf("creating the folder of the screenshots: %w", err)
		}
		if err := os.WriteFile(path, content, screenshotFileMode); err != nil {
			return fmt.Errorf("saving the screenshot: %w", err)
		}
		each.Screenshots, each.Told = append(each.Screenshots, name), false
		return nil
	})
}

// RemoveScreenshot deletes an image of a case.
func (tests *TestService) RemoveScreenshot(taskID string, caseID int, name string) error {
	return tests.change(taskID, func(list *TestList) error {
		each, err := list.find(caseID)
		if err != nil {
			return err
		}
		index := slices.Index(each.Screenshots, name)
		if index < 0 {
			return invalid("this image is no longer on the case")
		}
		if err := os.Remove(tests.pathOf(taskID, name)); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("deleting the screenshot: %w", err)
		}
		each.Screenshots = slices.Delete(each.Screenshots, index, index+1)
		return nil
	})
}

// Screenshot returns an image of the list of a task as a data URL.
func (tests *TestService) Screenshot(taskID string, name string) (string, error) {
	list, err := tests.repository.testList(taskID)
	if err != nil {
		return "", err
	}
	if !slices.ContainsFunc(list.Cases, func(each TestCase) bool { return slices.Contains(each.Screenshots, name) }) {
		return "", invalid("this image is not in the list")
	}
	content, err := os.ReadFile(tests.pathOf(taskID, name))
	if err != nil {
		return "", fmt.Errorf("reading the screenshot: %w", err)
	}
	for mediaType, extension := range screenshotExtensions {
		if extension == filepath.Ext(name) {
			return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(content), nil
		}
	}
	return "", invalid("this image cannot be shown")
}

func (tests *TestService) removeScreenshots(taskID string) error {
	if taskID == "" {
		return nil
	}
	return os.RemoveAll(filepath.Dir(tests.pathOf(taskID, "any")))
}
