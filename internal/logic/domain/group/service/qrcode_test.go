package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/makiuchi-d/gozxing"
	zx_qrcode "github.com/makiuchi-d/gozxing/qrcode"
	"github.com/skip2/go-qrcode"
	deqrcode "github.com/tuotoo/qrcode"
	"image"
	"image/png"
	"io/ioutil"
	"os"
	"testing"
	"time"
)

func TestGenQrCode(t *testing.T) {
	qrcode.WriteFile("https://blog.csdn.net/yang731227", qrcode.Medium, 256, "./qrcode.png")
}

func TestGenQrCode2(t *testing.T) {
	//qr, _ := qrcode.New("https://blog.csdn.net/yang731227", qrcode.Medium)
	qrInfo := QRCodeInfo{
		Guuid:       "47d5015e-a62c-4477-85ab-ac12937191d8",
		Inviter:     "1ee0edac-1311-8863-3cd1-fcdf78f399a4",
		GeneratedAt: time.Now(),
		Expiration:  time.Minute,
	}
	data, _ := json.Marshal(qrInfo)
	qr, _ := qrcode.New(string(data), qrcode.Medium)
	qr.DisableBorder = true
	img := qr.Image(256)
	buffer := new(bytes.Buffer)
	png.Encode(buffer, img)
	ioutil.WriteFile("qrcode.png", buffer.Bytes(), os.ModePerm)
}

func TestScanQrCode2(t *testing.T) {
	// 读取二维码
	fi, err := os.Open("./qrcode.png")
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer fi.Close()
	// 解析二维码
	img, _, _ := image.Decode(fi)
	bmp, _ := gozxing.NewBinaryBitmapFromImage(img)
	qrReader := zx_qrcode.NewQRCodeReader()
	result, err := qrReader.Decode(bmp, nil)
	if result == nil || err != nil {
		fmt.Println(err)
		return
	}
	//fmt.Println(result)

	codeInfo := QRCodeInfo{}
	if err := json.Unmarshal([]byte(result.String()), &codeInfo); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("codeInfo:", codeInfo)
}

// 弃用
func TestScanQrCode(t *testing.T) {
	fi, err := os.Open("./qrcode.png")
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer fi.Close()
	qrmatrix, err := deqrcode.Decode(fi)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	fmt.Println(qrmatrix.Content)
}
