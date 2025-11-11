package api

import (
	"fmt"
	"image"
	"image/draw"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

func (api *API) CreatePage(links []string) (image.Image, error) {
	if len(links) == 0 {
		return nil, nil
	}

	grid := map[int]map[int]image.Image{}
	for _, link := range links {
		row, col, img, err := api.getImage(link)
		if err != nil {
			return nil, fmt.Errorf("failed to get image from %s: %s", link, err)
		}
		if _, ok := grid[row]; !ok {
			grid[row] = make(map[int]image.Image)
		}
		grid[row][col] = img
	}

	width, height := 0, 0
	for _, img := range grid[0] {
		width += img.Bounds().Dx()
	}
	for _, row := range grid {
		height += row[0].Bounds().Dy()
	}

	canvasRect := image.Rectangle{image.Point{0, 0}, image.Point{width, height}}
	canvas := image.NewRGBA(canvasRect)

	x, y := 0, 0
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			draw.Draw(canvas, image.Rectangle{image.Point{x, y}, image.Point{x + grid[i][j].Bounds().Dx(), y + grid[i][j].Bounds().Dy()}}, grid[i][j], image.Point{}, draw.Src)
			// move to next col
			x += grid[i][j].Bounds().Dx()
		}

		// move to next row
		x = 0
		y += grid[i][0].Bounds().Dy()
	}

	return canvas, nil
}

func (api *API) getImage(link string) (int, int, image.Image, error) {
	row, col, err := imageIndex(link)
	if err != nil {
		return 0, 0, nil, fmt.Errorf("failed to parse image index: %s", err)
	}

	req, err := http.NewRequest(http.MethodGet, link, nil)
	if err != nil {
		return row, col, nil, fmt.Errorf("failed to new request %s: %s", link, err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:126.0) Gecko/20100101 Firefox/126.0")
	resp, err := api.client.Do(req)
	if err != nil {
		return row, col, nil, fmt.Errorf("failed to get %s: %s", link, err)
	}
	if resp.StatusCode != http.StatusOK {
		return row, col, nil, fmt.Errorf("failed to get %s: unexpected status code %d", link, resp.StatusCode)
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return row, col, nil, fmt.Errorf("failed to decode: %s", err)
	}

	return row, col, img, nil
}

func imageIndex(link string) (int, int, error) {
	url, err := url.Parse(link)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse: %s", err)
	}
	segs := strings.Split(url.Path, "/")
	last := segs[len(segs)-1] // <page>_<row>_<col>.jpg
	last = strings.TrimSuffix(last, filepath.Ext(last))

	segs = strings.Split(last, "_")
	if len(segs) != 3 {
		return 0, 0, fmt.Errorf("unexpected last path segment %s", last)
	}

	row, err := strconv.Atoi(segs[1])
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse %s as row: %s", segs[1], err)
	}

	col, err := strconv.Atoi(segs[2])
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse %s as col: %s", segs[2], err)
	}

	return row, col, nil
}
