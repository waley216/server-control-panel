package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func zipDirectory(inputDir string, outputFile string) error {
	inputDir, err := filepath.Abs(inputDir)
	if err != nil {
		return err
	}
	outputFile, err = filepath.Abs(outputFile)
	if err != nil {
		return err
	}
	file, err := os.Create(outputFile)
	if err != nil {
		return err
	}
	defer file.Close()

	w := zip.NewWriter(file)
	defer w.Close()

	walker := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		relPath, err := filepath.Rel(inputDir, path)
		if err != nil {
			return err
		}

		f, err := w.Create(relPath)
		if err != nil {
			return err
		}

		_, err = io.Copy(f, file)
		if err != nil {
			return err
		}

		return nil
	}
	return filepath.Walk(inputDir, walker)
}

var localTimeZone time.Location = *time.FixedZone("MSK", 3*60*60)

func (c *MinecraftController) backupServer(restartEvent *ServerRestartEvent, worldDir string) {
	config := c.ConfigStorage.Config
	modpackName := restartEvent.TargetServerId
	for _, option := range config.ServerOptions {
		if option.Id == restartEvent.TargetServerId {
			modpackName = option.Name
		}
	}
	fileName := fmt.Sprintf(
		"World %s %s %s.zip",
		modpackName,
		time.Now().In(&localTimeZone).Format("02.01.2006"),
		restartEvent.BackupName,
	)
	targetDir := filepath.Join(config.BackupDir, restartEvent.TargetServerId)
	err := os.MkdirAll(targetDir, os.ModePerm)
	if err != nil {
		fmt.Printf("Error creating directory %s: %s\n", targetDir, err.Error())
		return
	}
	targetZip := filepath.Join(targetDir, fileName)
	err = zipDirectory(worldDir, targetZip)
	if err != nil {
		fmt.Printf("Error zipping backup %s: %s\n", fileName, err.Error())
		return
	}
	fmt.Printf("Successfully created backup %s\n", fileName)
}
