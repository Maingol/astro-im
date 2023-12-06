package mglog

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestReadDir(t *testing.T) {
	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Println("无法获取当前工作目录：", err)
		return
	}

	// 通过filepath包获取目录名
	dirName := filepath.Base(currentDir)
	fmt.Println("当前所在目录名：", dirName)
}
