package file

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"gitee.com/starlink-world/astro-im/pkg/util"
	"github.com/disintegration/imaging"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/ioutil"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	LINE  = 132 //最终图片的像素大小固定为132
	GAP   = 2   // 图片的间隙
	SIGMA = 1   //图片清晰度（值越小，图片越清晰）
)

func MakeGroupAvatar(avatars []string) (string, error) {
	defer util.RecoverPanic(logger.Logger)
	// 下载头像
	m := multiGetImages(avatars)
	// 拼接头像
	return imageCompose(fmt.Sprintf("./temp/group_avatar/result_%d.png", time.Now().UnixNano()), m, GAP)
}

func multiGetImages(urls []string) map[int]image.Image {
	var w = sync.WaitGroup{}
	w.Add(len(urls))

	imageCount := len(urls)
	imgNumInLine := getImageNumInline(imageCount)
	imageSize := getSmallImageSize(LINE, imgNumInLine, GAP)

	m := make(map[int]image.Image)

	for i, url := range urls {
		go func(i int, url string, w *sync.WaitGroup) {
			img, err := downloadImage(imageSize, url, w)
			if err != nil {
				logger.Error("multiGetImages.downloadImage err", zap.Error(err))
				return
			}
			m[i] = img
		}(i, url, &w)

	}
	w.Wait()
	return m
}

// 下载一张图片
func downloadImage(imgSize int, url string, wg *sync.WaitGroup) (image.Image, error) {
	defer wg.Done()

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}
	resp, err := client.Get(url)
	if err != nil {
		return nil, errors.Wrapf(err, "client.Get err url:%s", url)
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return nil, errors.Wrapf(err, "image.Decode err url:%s", url)
	}

	img = imaging.Blur(imaging.Resize(img, imgSize, imgSize, imaging.Lanczos), SIGMA)

	return img, nil
}

func imageCompose(imagePath string, images map[int]image.Image, gap int) (string, error) {
	// 小图片的数量
	imageCount := len(images)
	imgNumInLine := getImageNumInline(imageCount)
	imageSize := getSmallImageSize(LINE, imgNumInLine, gap)

	backImg := imaging.New(LINE, LINE, color.NRGBA{R: 200, G: 200, B: 200, A: 255})

	imgIndex, x, y := 0, 0, 0
	oneCell := imageSize + gap
	for i := 0; i < imageCount; i++ {
		imgIndex = imageCount - i - 1
		img := images[imgIndex]

		x = LINE - oneCell*(i%imgNumInLine+1)
		if needOffsetX(i, imageCount, imgNumInLine) {
			offset := (imageSize + gap) / 2                 // 每次偏移距离
			times := imgNumInLine - imageCount%imgNumInLine // 偏移次数
			x -= offset * times
		}

		y = LINE - oneCell*(i/imgNumInLine+1)
		if needOffsetY(imageCount, imgNumInLine) {
			y -= (imageSize + gap) / 2
		}
		backImg = imaging.Paste(backImg, img, image.Pt(x, y))
	}

	// 创建图片目录
	imgDir := filepath.Dir(imagePath)
	if _, err := os.Stat(imgDir); os.IsNotExist(err) {
		err = os.MkdirAll(imgDir, os.ModePerm)
		if err != nil {
			return "", errors.Wrapf(err, "os.MkdirAll err imagePath:%s", imagePath)
		}
	}

	_, err := os.Create(imagePath)
	if err != nil {
		return "", errors.Wrapf(err, "os.Create err imagePath:%s", imagePath)
	}

	err = imaging.Save(backImg, imagePath)
	if err != nil {
		return "", errors.Wrapf(err, "imaging.Save err imagePath:%s", imagePath)
	}

	return uploadImgToIpfs(imagePath)
}

// 判断横轴坐标是否需要偏移
// 第一个加入盒子中的图片，index为0
func needOffsetX(index, imgCount, imgNumInLine int) bool {
	if imgCount == 1 {
		// 不必判断index直接返回true
		return true
	}

	if imgCount%imgNumInLine == 0 {
		// 图片数为2 4 6 9时不需要偏移，不必判断索引
		return false
	}

	if index+1 > (imgCount/imgNumInLine)*imgNumInLine {
		return true
	}

	return false
}

// 判断纵轴坐标是否需要偏移
func needOffsetY(imgCount, imgNumInLine int) bool {
	return imgCount == 1 || imgNumInLine*imgNumInLine-imgCount >= imgNumInLine
}

// 根据图片数量获取每行最多的图片数量
func getImageNumInline(imageNum int) int {
	return int(math.Ceil(math.Sqrt(float64(imageNum))))
}

// 根据盒子边长，每行最多的图片数量，获取小图片边长
func getSmallImageSize(line, imgNumInLine, gap int) int {
	divNum := imgNumInLine
	if imgNumInLine == 1 {
		// 只有一张图片时，盒子边长减去两个边距，再除以2
		divNum += 1
	}
	return (line - gap*(imgNumInLine+1)) / divNum
}

type IpfsResp struct {
	Code int `json:"code"`
	Data struct {
		Ok    bool `json:"ok"`
		Value struct {
			Cid     string    `json:"cid"`
			Created time.Time `json:"created"`
			Type    string    `json:"type"`
			Scope   string    `json:"scope"`
			Files   []struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"Files"`
		} `json:"Value"`
	} `json:"data"`
	Err string `json:"err"`
}

func uploadImgToIpfs(imagePath string) (string, error) {
	// Open the file
	file, err := os.Open(imagePath)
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
		return "", errors.Wrap(err, "writer.CreateFormFile err")
	}

	// Copy the file into the form file field
	_, err = io.Copy(formFile, file)
	if err != nil {
		return "", errors.Wrap(err, "io.Copy err")
	}

	// Close the multipart writer to set the correct ending boundary
	err = writer.Close()
	if err != nil {
		panic(err)
	}

	// Create the request
	req, err := http.NewRequest("POST", "https://api-wallet.walletamaze.com/user/v1/ipfs/upload", body)
	if err != nil {
		return "", errors.Wrap(err, "http.NewRequest err")
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send the request
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", errors.Wrap(err, "client.Do err")
	}
	defer resp.Body.Close()

	// Read the response body
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", errors.Wrap(err, "ioutil.ReadAll err")
	}

	var ipfsResp IpfsResp
	if err = json.Unmarshal(respBody, &ipfsResp); err != nil {
		return "", errors.Wrap(err, "json.Unmarshal err")
	}

	if err = os.Remove(imagePath); err != nil {
		return "", errors.Wrap(err, "os.Remove err")
	}

	// Convert the response body to a string and print it
	return fmt.Sprintf("https://%s.ipfs.nftstorage.link/%s", ipfsResp.Data.Value.Cid, ipfsResp.Data.Value.Files[0].Name), nil
}
