package plugins

import (
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

func TestIsOfficialRepository(t *testing.T) {
	official := []string{
		"https://github.com/on-overdrive/aws-plugin",
		"https://github.com/on-overdrive/aws-plugin.git",
		"https://GitHub.com/On-Overdrive/aws-plugin/",
		"git@github.com:on-overdrive/aws-plugin.git",
		"ssh://git@github.com/on-overdrive/aws-plugin.git",
	}
	for _, address := range official {
		if !isOfficialRepository(address) {
			t.Errorf("%s is not official", address)
		}
	}
	others := []string{
		"",
		"http://github.com/on-overdrive/aws-plugin",
		"https://github.com/on-overdrive",
		"https://github.com/someone/on-overdrive",
		"https://github.com/on-overdrive-fake/aws-plugin",
		"https://github.com.example.com/on-overdrive/aws-plugin",
		"https://github.com@example.com/on-overdrive/aws-plugin",
		"https://example.com/github.com/on-overdrive/aws-plugin",
		"git@example.com:on-overdrive/aws-plugin.git",
		"/home/someone/on-overdrive/aws-plugin",
	}
	for _, address := range others {
		if isOfficialRepository(address) {
			t.Errorf("%s is official", address)
		}
	}
}

func TestAPluginIsVerifiedWhileItHoldsWhatItsOfficialRepositoryHas(t *testing.T) {
	repository := pluginRepository(t, "remote")
	root := filepath.Join(t.TempDir(), "plugins")
	service, _ := newTestService(t, root)
	service.official = func(address string) bool { return address == repository }

	verified := func(descriptions []Description, err error) bool {
		t.Helper()
		if err != nil || len(descriptions) != 1 {
			t.Fatalf("descriptions = %+v, error = %v", descriptions, err)
		}
		return descriptions[0].Verified
	}
	if !verified(service.Install(repository, "")) {
		t.Fatal("a plugin of the official repository is not verified")
	}

	gittest.WriteFile(t, repository, ManifestFileName, `{"apiVersion":1,"identifier":"remote","name":"Remote","version":"2.0.0"}`)
	gittest.Run(t, repository, "commit", "--all", "--message", "release 2.0.0")
	if !verified(service.Update("remote")) {
		t.Fatal("the plugin is no longer verified once updated")
	}

	folder := filepath.Join(root, "remote")
	gittest.WriteFile(t, folder, "main.js", "changed()")
	if verified(service.Reload(), nil) {
		t.Fatal("a plugin changed on disk is verified")
	}
	gittest.Run(t, folder, "add", ".")
	gittest.Run(t, folder, "-c", "user.name=a", "-c", "user.email=a@example.com", "commit", "--message", "local change")
	if verified(service.Reload(), nil) {
		t.Fatal("a commit the official repository does not have is verified")
	}
	if verified(service.Update("remote")) {
		t.Fatal("updating verified a commit the official repository does not have")
	}
}

func TestAPluginThatOnlyClaimsTheOfficialRepositoryIsNotVerified(t *testing.T) {
	repository := pluginRepository(t, "remote")
	root := t.TempDir()
	gittest.Run(t, root, "clone", "--quiet", repository, "remote")
	service, _ := newTestService(t, root)
	service.official = func(string) bool { return true }
	if descriptions := service.Reload(); len(descriptions) != 1 || descriptions[0].Verified {
		t.Fatalf("descriptions = %+v", descriptions)
	}
}
