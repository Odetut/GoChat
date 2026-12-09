package utilities

import (
	"encoding/json"
	_ "embed"
)

type AppData struct {
	Version string `json:"Version"`
	AppName string `json:"AppName"`
	Release string `json:"Release"`
}
//go:embed AppInfo.json
var AppInfo []byte

func GetOwnAppData() (AppData, error) {
	// Open the file instantly into memory cause its small

	var data AppData

	if err := json.Unmarshal(AppInfo, &data); err != nil {
		return AppData{Version: "nil", AppName: "nil", Release: "nil"}, err
	}
	return data, nil
}

// Handle Extracting data from AppInfo.json and send back to the caller
