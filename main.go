package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

var patientNames = []string{
	"Smith^John", "Doe^Jane", "Garcia^Maria", "Johnson^Robert",
	"Williams^Sarah", "Brown^Michael", "Jones^Emily", "Miller^David",
	"Davis^Laura", "Wilson^James",
}

var studyDescriptions = []string{
	"CT Chest", "MRI Brain", "X-Ray Knee", "CT Abdomen", "MRI Spine",
}

func generateUID(index int) string {
	root := "1.2.826.0.1.3680043.8.498."
	suffix := fmt.Sprintf("%d.%d.%d", time.Now().UnixNano(), rand.Intn(99999), index)
	uid := root + suffix
	if len(uid) > 64 {
		uid = uid[:64]
	}
	return uid
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input-file> <count>\n", os.Args[0])
		os.Exit(1)
	}

	inputFile := os.Args[1]
	count, err := strconv.Atoi(os.Args[2])
	if err != nil || count < 1 {
		fmt.Fprintf(os.Stderr, "Error: count must be a positive integer\n")
		os.Exit(1)
	}

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %v\n", err)
		os.Exit(1)
	}

	outputDir := filepath.Join(filepath.Dir(inputFile), "..", "output")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	for i := 1; i <= count; i++ {
		outPath := filepath.Join(outputDir, fmt.Sprintf("output_%d.dcm", i))

		if err := os.WriteFile(outPath, data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", outPath, err)
			os.Exit(1)
		}

		studyUID := generateUID(i)
		seriesUID := generateUID(i + count)
		sopUID := generateUID(i + count*2)
		patientID := fmt.Sprintf("P%08d", rand.Intn(100000000))
		patientName := patientNames[rand.Intn(len(patientNames))]
		studyDesc := studyDescriptions[rand.Intn(len(studyDescriptions))]

		cmd := exec.Command("dcmodify",
			"-m", fmt.Sprintf("(0020,000D)=%s", studyUID),
			"-m", fmt.Sprintf("(0020,000E)=%s", seriesUID),
			"-m", fmt.Sprintf("(0008,0018)=%s", sopUID),
			"-m", fmt.Sprintf("(0010,0020)=%s", patientID),
			"-m", fmt.Sprintf("(0010,0010)=%s", patientName),
			"-m", fmt.Sprintf("(0008,1030)=%s", studyDesc),
			"-nb",
			outPath,
		)
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error running dcmodify on %s: %v\n", outPath, err)
			os.Exit(1)
		}

		fmt.Printf("Generated %s\n", outPath)
	}
}
