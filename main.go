package main

import (
	"flag"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"

	"github.com/gen2brain/go-fitz"
)

func main() {
	// 1. 定义命令行参数
	inputPath := flag.String("i", "", "输入PDF文件路径")
	firstPage := flag.Int("f", 1, "起始页码 (从1开始)")
	lastPage := flag.Int("l", 0, "结束页码 (包含，默认到最后一页)")
	flag.Parse()

	if *inputPath == "" {
		fmt.Fprintln(os.Stderr, "错误: 必须通过 -i 指定输入PDF文件")
		flag.Usage()
		os.Exit(1)
	}

	// 2. 打开PDF文档
	doc, err := fitz.New(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "打开PDF失败: %v\n", err)
		os.Exit(1)
	}
	defer doc.Close()

	totalPages := doc.NumPage()
	if totalPages == 0 {
		fmt.Fprintln(os.Stderr, "PDF文件没有页面")
		os.Exit(1)
	}

	// 3. 校验并调整页面范围
	if *firstPage < 1 {
		*firstPage = 1
	}
	if *lastPage == 0 || *lastPage > totalPages {
		*lastPage = totalPages
	}
	if *firstPage > *lastPage {
		fmt.Fprintf(os.Stderr, "起始页 %d 不能大于结束页 %d\n", *firstPage, *lastPage)
		os.Exit(1)
	}

	// 4. 计算需要导出的总页数，并确定文件名数字的位数
	exportCount := *lastPage - *firstPage + 1
	digits := len(fmt.Sprintf("%d", exportCount)) // 例如导出100页，digits=3

	fmt.Printf("PDF 共 %d 页，将导出第 %d 页到第 %d 页，共 %d 张图片 (文件名数字位数: %d)\n",
		totalPages, *firstPage, *lastPage, exportCount, digits)

	// 5. 遍历指定范围，渲染并保存为 JPEG
	for pageNum := *firstPage; pageNum <= *lastPage; pageNum++ {
		// go-fitz 的页码索引从0开始，需要减1
		img, err := doc.Image(pageNum - 1)
		if err != nil {
			fmt.Fprintf(os.Stderr, "渲染第 %d 页失败: %v\n", pageNum, err)
			continue
		}

		// 构造文件名: page_数字.jpeg
		// 数字部分使用导出序号（从1开始），而不是PDF的绝对页码
		exportIndex := pageNum - *firstPage + 1
		fileName := fmt.Sprintf("page_%0*d.jpeg", digits, exportIndex)
		outputPath := filepath.Join(".", fileName) // 保存到当前目录，可自行修改

		f, err := os.Create(outputPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "创建文件 %s 失败: %v\n", outputPath, err)
			continue
		}

		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 90})
		f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "编码第 %d 页为JPEG失败: %v\n", pageNum, err)
			os.Remove(outputPath) // 清理不完整的文件
			continue
		}

		fmt.Printf("已导出: %s\n", fileName)
	}
}
