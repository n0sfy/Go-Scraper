package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
)

func main() {
	
	art := `
  ________.__  __      ________        __  .__        
 /  _____/|__|/  |_   /  _____/  _____/  |_|__|______ 
/   \  ___|  \   __\ /   \  ____/ __ \   __\  \_  __ \
\    \_\  \  ||  |   \    \_\  \  ___/|  | |  ||  | \/
 \______  /__||__|    \______  /\___  >__| |__||__|   
        \/                   \/     \/                
`

 fmt.Println(art)

	fmt.Print("URL giriniz: ")
	var urlstr string
	fmt.Scanln(&urlstr)

	resp, err := http.Get(urlstr)
	if err != nil {
		log.Fatal("Siteye ulaşılamadı (DNS/İnternet Hatası): ", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		log.Fatal("HATA: ", resp.Status)
	}

	ctx, cancel := chromedp.NewContext(
		context.Background(),
	)
	defer cancel()


	var screenshotBuffer []byte
	var html string
	var link []*cdp.Node

	err = chromedp.Run(ctx,
		chromedp.Navigate(urlstr),
		chromedp.Sleep(time.Second*1),
		chromedp.Nodes("a", &link),

		chromedp.OuterHTML("html", &html),
		chromedp.FullScreenshot(&screenshotBuffer, 100),
	)

	if err != nil {
		log.Fatal("Hata: Sayfa bulunamadı 404 ", err)
	}

	err = os.WriteFile("site_data.html", []byte(html), 0644)
	if err != nil {
		log.Fatal("Hata: Html getirilemedi.")
	}

	err = os.WriteFile("screenshot.png", screenshotBuffer, 0644)
	if err != nil {
		log.Fatal("Hata: Ekran görüntüsü getirilemedi. ", err)
	}

	var linktxt string

	for _, n := range link {
		linktxt += n.AttributeValue("href") + "\n"
	}
	err = os.WriteFile("linkler.txt", []byte(linktxt), 0644)
	if err != nil {
		log.Fatal("Hata: Linkler getirilemedi.")
	}

	fmt.Println("İşlem başarılı.")

}
