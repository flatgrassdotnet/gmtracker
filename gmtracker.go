/*
	gmtracker - the garry's mod 12 server browser
	Copyright (C) 2024-2026  patapancakes <patapancakes@pagefault.games>

	This program is free software: you can redistribute it and/or modify
	it under the terms of the GNU Affero General Public License as published by
	the Free Software Foundation, either version 3 of the License, or
	(at your option) any later version.

	This program is distributed in the hope that it will be useful,
	but WITHOUT ANY WARRANTY; without even the implied warranty of
	MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
	GNU Affero General Public License for more details.

	You should have received a copy of the GNU Affero General Public License
	along with this program.  If not, see <http://www.gnu.org/licenses/>.
*/

package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare"
	"github.com/syumai/workers-go/cloudflare/fetch"
)

var (
	cache Cache

	//go:embed templates
	templates      embed.FS
	TemplatesFS, _ = fs.Sub(templates, "templates")

	tmpl = template.Must(template.New("list.html").Funcs(template.FuncMap{"region": region, "platform": platform}).ParseFS(TemplatesFS, "list.html"))
)

type Cache struct {
	LastUpdate time.Time
	Servers    []ServerInfo
}

type GetServerListResponse struct {
	Response struct {
		Servers []ServerInfo `json:"servers"`
	} `json:"response"`
}

type ServerInfo struct {
	Address       string `json:"addr"`
	GamePort      int    `json:"gameport"`
	SteamID       string `json:"steamid"`
	Name          string `json:"name"`
	AppID         int    `json:"appid"`
	GameDirectory string `json:"gamedir"`
	Version       string `json:"version"`
	Product       string `json:"product"`
	Region        int    `json:"region"`
	Players       int    `json:"players"`
	MaxPlayers    int    `json:"max_players"`
	Bots          int    `json:"bots"`
	Map           string `json:"map"`
	Secure        bool   `json:"secure"`
	Dedicated     bool   `json:"dedicated"`
	OS            string `json:"os"`
	GameType      string `json:"gametype"`
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		si, err := update()
		if err != nil {
			log.Printf("update failed: %s", err)
		}

		err = tmpl.Execute(w, si)
		if err != nil {
			log.Printf("response generation failed: %s", err)
			http.Error(w, "failed to generate response!", http.StatusInternalServerError)
		}
	})
	workers.Serve(nil)
}

func update() (Cache, error) {
	if time.Now().Before(cache.LastUpdate.Add(time.Minute)) {
		return cache, nil
	}

	v := make(url.Values)

	v.Add("filter", `\appid\4000\version_match\1.*`)
	v.Add("key", cloudflare.Getenv("STEAM_API_KEY"))

	req, err := fetch.NewRequest(context.TODO(), http.MethodGet, fmt.Sprintf("https://api.steampowered.com/IGameServersService/GetServerList/v1/?%s", v.Encode()), nil)
	if err != nil {
		return cache, err
	}

	r, err := fetch.NewClient().Do(req, nil)
	if err != nil {
		return cache, err
	}

	var response GetServerListResponse
	err = json.NewDecoder(r.Body).Decode(&response)
	if err != nil {
		return cache, err
	}

	cache.LastUpdate = time.Now()
	cache.Servers = response.Response.Servers

	return cache, nil
}

func region(region int) string {
	switch region {
	case 0:
		return "US - East"
	case 1:
		return "US - West"
	case 2:
		return "South America"
	case 3:
		return "Europe"
	case 4:
		return "Asia"
	case 5:
		return "Australia"
	case 6:
		return "Middle East"
	case 7:
		return "Africa"
	}

	return "World"
}

func platform(platform string) string {
	switch platform {
	case "w":
		return "Windows"
	case "m":
		return "Mac"
	case "l":
		return "Linux"
	}

	return "Other"
}
