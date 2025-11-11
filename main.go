package main

import (
	"fmt"
	"image/jpeg"
	"log"
	"os"

	"github.com/spf13/pflag"
	"github.com/zhouhaibing089/qikan/api"
)

var (
	year  int
	issue int
	name  string
	pages int
	from  int
)

func init() {
	pflag.StringVar(&name, "name", "", "The name of this magazine")
	pflag.IntVar(&year, "year", 0, "The year when this magazine was issued")
	pflag.IntVar(&issue, "issue", 0, "The issue number of this magazine")
	pflag.IntVar(&pages, "pages", 0, "The total number of pages")
	pflag.IntVar(&from, "from", 1, "The first page to start from")
}

func main() {
	pflag.Parse()

	api := api.New()
	for i := from; i <= pages; i++ {
		pageImages, err := api.GetPageImages(year, issue, name, i)
		if err != nil {
			log.Fatalf("failed to get page images: %s", err)
		}

		img, err := api.CreatePage(pageImages)
		if err != nil {
			log.Fatalf("failed to create page image: %s", err)
		}

		file, err := os.Create(fmt.Sprintf("%2d.jpg", i))
		if err != nil {
			log.Fatalf("failed to create file: %s", err)
		}
		jpeg.Encode(file, img, &jpeg.Options{Quality: 100})
	}
}
