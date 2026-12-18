//go:build !bindings

package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFindBestAssetPrefersWindowsInstallerOverZip(t *testing.T) {
	assets := []githubAsset{
		{Name: "WeKnora-lite_0.9.1_windows_amd64.zip", BrowserDownloadURL: "https://example.com/lite.zip"},
		{Name: "WeKnora Lite-amd64-installer.exe", BrowserDownloadURL: "https://example.com/lite-installer.exe"},
	}

	url, name := findBestAsset(assets, "amd64")
	require.Equal(t, "https://example.com/lite-installer.exe", url)
	require.Equal(t, "WeKnora Lite-amd64-installer.exe", name)
}

func TestFindBestAssetIgnoresZipOnlyRelease(t *testing.T) {
	assets := []githubAsset{
		{Name: "WeKnora-lite_0.9.1_windows_amd64.zip", BrowserDownloadURL: "https://example.com/lite.zip"},
	}

	url, name := findBestAsset(assets, "amd64")
	require.Empty(t, url)
	require.Empty(t, name)
}
