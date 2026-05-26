// Copyright 2022 Fortio Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package rapi // import "fortio.org/fortio/rapi"

import (

	//nolint:gosec // md5 is mandated by tsv format, not our choice

	"net/http"
	"sync"
	"time"
)

const (
	JSONExtension = ".json"
	DataDir       = "data/"
)

// DataList returns the .json files/entries in data dir.
func DataList() (dataList []string) { _ = "STUB: not implemented"; return nil }

// Newest files at the top:

type tsvCache struct {
	cachedDirTime time.Time
	cachedResult  []byte
}

var (
	gTSVCache      tsvCache
	gTSVCacheMutex = &sync.Mutex{}
	// Starts and end with / where the UI is running from, prefix to data etc.
	uiPath string
	// Base URL used for index - useful when running under an ingress with prefix. can be empty otherwise.
	baseURL string
)

// SendTSVDataIndex is the index format for gcloud transfer
// https://cloud.google.com/storage/transfer/create-url-list
func SendTSVDataIndex(urlPrefix string, w http.ResponseWriter) { _ = "STUB: not implemented"; return }

// Kind of a long time to hold a lock... hopefully the FS doesn't hang...

//nolint:gosec // This isn't a crypto hash, more like a checksum - and mandated by the spec above, not our choice

// Cloud transfer requires ETag

func sendHTMLDataIndex(w http.ResponseWriter) { _ = "STUB: not implemented"; return }

// GetDataURL gives the url of the data/ dir either using configured `-base-url` and ui path
// from the incoming Host header.
func GetDataURL(r *http.Request) string {
	_ = "STUB: not implemented"
	// Ingress effect / baseURL support:
	return ""
}

// The Host header includes original host/port, only missing is the proto:

// base has been cleaned of trailing / in fortio_main

func ID2URL(r *http.Request, id string) string { _ = "STUB: not implemented"; return "" }

// LogAndFilterDataRequest logs the data request.
func LogAndFilterDataRequest(h http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

func AddDataHandler(mux *http.ServeMux, baseurl, uipath, datadir string) {
	_ = "STUB: not implemented"
	return
}
