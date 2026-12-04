package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
)

func getVideoAspectRatio(filePath string) (string, error) {
	type JSON struct {
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"streams"`
	}

	cmd := exec.Command("ffprobe", "-v", "error", "-print_format", "json", "-show_streams", filePath)
	buf := bytes.Buffer{}
	cmd.Stdout = &buf
	err := cmd.Run()

	if err != nil {
		return "", err
	}

	data := JSON{}
	err = json.Unmarshal(buf.Bytes(), &data)
	if err != nil {
		return "", err
	}

	ratio := data.Streams[0].Width / data.Streams[0].Height

	if ratio == 1 {
		return "16:9", nil
	} else if ratio == 0 {
		return "9:16", nil
	}

	return "other", nil
}
