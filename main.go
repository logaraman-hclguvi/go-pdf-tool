package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ledongthuc/pdf"
)

func main() {

	pdfFile := "sample_resume.pdf"

	fmt.Println("PDF EXTRACTION COMPARISON . . . .")

	// 1. ledongthuc/pdf

	fmt.Println("\n1. Extracting with ledongthuc/pdf...")

	pdfText, err := extractWithPDF(pdfFile)
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("ledongthuc-output.txt", []byte(pdfText), 0644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Saved: ledongthuc-output.txt")

	// 2. Convert PDF pages to PNG

	fmt.Println("\n 2 Converting PDF pages to images...")

	err = convertPDFToImages(pdfFile)
	if err != nil {
		log.Fatal(err)
	}

	// 3. Tesseract OCR

	fmt.Println("\n 3 Running Tesseract OCR...")

	ocrText, err := runTesseract()
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("tesseract-output.txt", []byte(ocrText), 0644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Saved: tesseract-output.txt")

	// Finished
	fmt.Println("             COMPLETE")

	fmt.Println("\nCompare these two files:")

	fmt.Println("1. ledongthuc-output.txt")
	fmt.Println("2. tesseract-output.txt")
}


// ledongthuc/pdf

func extractWithPDF(fileName string) (string, error) {

	file, reader, err := pdf.Open(fileName)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var result strings.Builder

	for pageNumber := 1; pageNumber <= reader.NumPage(); pageNumber++ {

		page := reader.Page(pageNumber)

		text, err := page.GetPlainText(nil)
		if err != nil {
			return "", err
		}

		result.WriteString(fmt.Sprintf("PAGE %d\n", pageNumber))

		result.WriteString(text)
		result.WriteString("\n")
	}

	return result.String(), nil
}


// PDF → PNG

func convertPDFToImages(pdfFile string) error {

	// Delete old images first
	oldImages, _ := filepath.Glob("ocr-page-*.png")

	for _, image := range oldImages {
		os.Remove(image)
	}

	// pdftoppm command:
	//
	// pdftoppm -png -r 300 logaramankd_resume.pdf ocr-page
	//
	// Result:
	// ocr-page-1.png
	// ocr-page-2.png

	cmd := exec.Command(
		"pdftoppm",
		"-png",
		"-r",
		"300",
		pdfFile,
		"ocr-page",
	)

	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Errorf(
			"pdftoppm failed: %v\n%s",
			err,
			string(output),
		)
	}

	fmt.Println("PDF converted to PNG successfully.")

	return nil
}


// Tesseract

func runTesseract() (string, error) {

	files, err := filepath.Glob("ocr-page-*.png")
	if err != nil {
		return "", err
	}

	if len(files) == 0 {
		return "", fmt.Errorf("no OCR page images found")
	}

	var result strings.Builder

	for _, imageFile := range files {

		fmt.Println("OCR:", imageFile)

		// Tesseract:
		//
		// tesseract image.png stdout -l eng --psm 3
		//
		// stdout means:
		// return OCR text directly to our Go program

		cmd := exec.Command(
			"tesseract",
			imageFile,
			"stdout",
			"-l",
			"eng",
			"--psm",
			"3",
		)

		output, err := cmd.CombinedOutput()

		if err != nil {
			return "", fmt.Errorf(
				"tesseract failed for %s: %v\n%s",
				imageFile,
				err,
				string(output),
			)
		}

		result.WriteString(fmt.Sprintf("%s\n", imageFile))

		result.WriteString(string(output))
		result.WriteString("\n")
	}

	return result.String(), nil
}

