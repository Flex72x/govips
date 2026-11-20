package vips

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRotateLoadedAnimationPages(t *testing.T) {
	require.NoError(t, Startup(nil))

	params := NewImportParams()
	params.NumPages.Set(2)
	img, err := LoadImageFromFile(resources+"gif-animated.gif", params)
	require.NoError(t, err)
	defer img.Close()

	width, pageHeight := img.Width(), img.PageHeight()
	require.Greater(t, img.Pages(), 2)
	require.Equal(t, 2*pageHeight, img.Height())
	require.NoError(t, img.Rotate(Angle90))
	require.Equal(t, pageHeight, img.Width())
	require.Equal(t, 2*width, img.Height())
	require.Equal(t, width, img.PageHeight())
}

func TestFlipLoadedAnimationKeepsFrameOrder(t *testing.T) {
	require.NoError(t, Startup(nil))

	params := NewImportParams()
	params.NumPages.Set(-1)
	img, err := LoadImageFromFile(resources+"gif-animated.gif", params)
	require.NoError(t, err)
	defer img.Close()

	width, pageHeight := img.Width(), img.PageHeight()
	pages := img.Height() / pageHeight
	require.Greater(t, pages, 1)
	want := make([][]float64, pages)
	for page := range pages {
		want[page], err = img.GetPoint(width/3, page*pageHeight+pageHeight/2)
		require.NoError(t, err)
	}

	require.NoError(t, img.Flip(DirectionVertical))
	require.Equal(t, pages*pageHeight, img.Height())
	require.Equal(t, pageHeight, img.PageHeight())
	for page, pixel := range want {
		got, err := img.GetPoint(width/3, page*pageHeight+pageHeight-1-pageHeight/2)
		require.NoError(t, err)
		require.Equal(t, pixel, got, "frame %d", page)
	}
}
