package file

import (
	"bytes"
	"fmt"
	"github.com/disintegration/imaging"
	"image"
	"image/color"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMergeAvatar(t *testing.T) {
	//avatars := []string{
	//	"https://bafybeicchkr37puieiyzl6lh6dsjauab7nwee6ysksmkxumhdcl6af6v7q.ipfs.nftstorage.link/aImage.png",
	//	"https://bafybeieym4yrh7m4w5qjb3gaonniefpnyd3lbpxbj47nzxd2xdwsuqqxla.ipfs.nftstorage.link/aImage.png",
	//	"https://bafybeihfrpvkfxudo2326vi72upqam3kqd5kpxls5ysewsmyolwes6d5be.ipfs.nftstorage.link/aImage.png",
	//	"https://bafybeihfrpvkfxudo2326vi72upqam3kqd5kpxls5ysewsmyolwes6d5be.ipfs.nftstorage.link/aImage.png",
	//	"https://bafybeihfrpvkfxudo2326vi72upqam3kqd5kpxls5ysewsmyolwes6d5be.ipfs.nftstorage.link/aImage.png",
	//}

	/*
		https://bafybeia6ptybgnoh4nyvl5u3fzwdefliipkqdfr7dxphm7ukhyu7csuzte.ipfs.nftstorage.link/刘强东.jpeg https://bafybeieym4yrh7m4w5qjb3gaonnieyd3lbpxbj47nzxd2xdwsuqqxla.ipfs.nftstorage.link/aImage.png https://bafybeid5njik7usv7mdh7htjcmczserb2p3bctpung3s5erx5r5zotdrn4.ipfs.nftstorage.link/马化腾.webp]
	*/

	avatars := []string{
		"https://bafybeia6ptybgnoh4nyvl5u3fzwdefliipkqdfr7dxphm7ukhyu7csuzte.ipfs.nftstorage.link/刘强东.jpeg",
		"https://bafybeieym4yrh7m4w5qjb3gaonniefpnyd3lbpxbj47nzxd2xdwsuqqxla.ipfs.nftstorage.link/aImage.png",
		"https://bafybeigrpidsw7aw5c7rrsypemp42hyeqf665nxwnpclao2tzxabuvxk3q.ipfs.nftstorage.link/mayun.png",
	}
	// 下载头像
	m := multiGetImages(avatars)
	avatarUrl, _ := imageCompose(fmt.Sprintf("./temp/group_avatar/result_%d.png", time.Now().UnixNano()), m, GAP)
	m = map[int]image.Image{}
	fmt.Println("avatarUrl:", avatarUrl)
}

func imageComposeForTest(imagePath string, localPaths []string, gap int) {
	backImg := imaging.New(500, 500, color.NRGBA{200, 200, 200, 255})
	resizeImg, _ := imaging.Open(localPaths[0])
	resizeImg = imaging.Resize(resizeImg, 80, 80, imaging.Lanczos)
	// 原点在左上角，向右为横轴正方向，向下为纵轴正方向
	backImg = imaging.Paste(backImg, resizeImg, image.Pt(60, 10))
	_ = imaging.Save(backImg, imagePath)
}

func TestUploadImgToIpfs(t *testing.T) {
	// Open the file
	file, err := os.Open("/Users/leeco/JetbrainsWorkplace/GoLand/starlink-world/astro-im/pkg/file/temp/group_avatar/result.png")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Create a buffer to store the multipart form data
	body := &bytes.Buffer{}

	// Create a multipart writer
	writer := multipart.NewWriter(body)

	// Create a new form file field
	formFile, err := writer.CreateFormFile("files", filepath.Base(file.Name()))
	if err != nil {
		panic(err)
	}

	// Copy the file into the form file field
	_, err = io.Copy(formFile, file)
	if err != nil {
		panic(err)
	}

	// Close the multipart writer to set the correct ending boundary
	err = writer.Close()
	if err != nil {
		panic(err)
	}

	// Create the request
	req, err := http.NewRequest("POST", "https://api-wallet.walletamaze.com/user/v1/ipfs/upload", body)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	// Read the response body
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	// Convert the response body to a string and print it
	fmt.Println(string(respBody))
}
