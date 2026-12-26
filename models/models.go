package models

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/knqyf263/go-cpe/common"
	"github.com/knqyf263/go-cpe/naming"
	"github.com/spf13/viper"
	"gorm.io/gorm"

	"github.com/vulsio/go-cpe-dictionary/util"
)

// LatestSchemaVersion manages the Schema version used in the latest go-cpe-dictionary.
const LatestSchemaVersion = 2

// FetchMeta has meta information about fetched data
type FetchMeta struct {
	gorm.Model        `json:"-"`
	GoCPEDictRevision string
	SchemaVersion     uint
	LastFetchedAt     time.Time
}

// OutDated checks whether last fetched feed is out dated
func (f FetchMeta) OutDated() bool {
	return f.SchemaVersion != LatestSchemaVersion
}

// FetchType :
type FetchType string

const (
	// NVD :
	NVD FetchType = "nvd"
	// JVN :
	JVN FetchType = "jvn"
	// Vuls :
	Vuls FetchType = "vls"
)

// FetchedCPEs :
type FetchedCPEs struct {
	CPEs       []FetchedCPE
	Deprecated []FetchedCPE
}

// FetchedCPE :
type FetchedCPE struct {
	Title string   `json:"title,omitempty"`
	CPEs  []string `json:"cpes,omitempty"`
}

// CategorizedCpe :
// https://cpe.mitre.org/specification/CPE_2.3_for_ITSAC_Nov2011.pdf
type CategorizedCpe struct {
	ID              int64     `json:"-"`
	FetchType       FetchType `gorm:"type:varchar(3)"`
	Title           string    `gorm:"type:text;index:idx_categorized_cpe_title,length:255"`
	CpeURI          string    `gorm:"type:varchar(255);index:idx_categorized_cpe_cpe_uri"`
	CpeFS           string    `gorm:"type:varchar(255)"`
	Part            string    `gorm:"type:varchar(255)"`
	Vendor          string    `gorm:"type:varchar(255);index:idx_categorized_cpe_vendor"`
	Product         string    `gorm:"type:varchar(255);index:idx_categorized_cpe_product"`
	Version         string    `gorm:"type:varchar(255)"`
	Update          string    `gorm:"type:varchar(255)"`
	Edition         string    `gorm:"type:varchar(255)"`
	Language        string    `gorm:"type:varchar(255)"`
	SoftwareEdition string    `gorm:"type:varchar(255)"`
	TargetSoftware  string    `gorm:"type:varchar(255)"`
	TargetHardware  string    `gorm:"type:varchar(255)"`
	Other           string    `gorm:"type:varchar(255)"`
	Deprecated      bool
}

// ConvertToModels :
func ConvertToModels(cpes []FetchedCPE, fetchType FetchType, deprecated bool) []CategorizedCpe {
	reqChan := make(chan FetchedCPE, len(cpes))
	resChan := make(chan *CategorizedCpe, len(cpes))
	defer close(reqChan)
	defer close(resChan)

	go func() {
		for _, cpe := range cpes {
			reqChan <- cpe
		}
	}()

	unbindFn := naming.UnbindFS
	if fetchType == JVN {
		unbindFn = naming.UnbindURI
	}
	tasks := util.GenWorkers(viper.GetInt("threads"), 0)
	for range cpes {
		tasks <- func() {
			cpe := <-reqChan
			for _, c := range cpe.CPEs {
				wfn, err := unbindFn(c)
				if err != nil {
					resChan <- nil
				}
				resChan <- &CategorizedCpe{
					FetchType:       fetchType,
					Title:           sanitizeUTF8(cpe.Title),
					CpeURI:          sanitizeUTF8(naming.BindToURI(wfn)),
					CpeFS:           sanitizeUTF8(naming.BindToFS(wfn)),
					Part:            sanitizeUTF8(wfn.GetString(common.AttributePart)),
					Vendor:          sanitizeUTF8(wfn.GetString(common.AttributeVendor)),
					Product:         sanitizeUTF8(wfn.GetString(common.AttributeProduct)),
					Version:         sanitizeUTF8(wfn.GetString(common.AttributeVersion)),
					Update:          sanitizeUTF8(wfn.GetString(common.AttributeUpdate)),
					Edition:         sanitizeUTF8(wfn.GetString(common.AttributeEdition)),
					Language:        sanitizeUTF8(wfn.GetString(common.AttributeLanguage)),
					SoftwareEdition: sanitizeUTF8(wfn.GetString(common.AttributeSwEdition)),
					TargetSoftware:  sanitizeUTF8(wfn.GetString(common.AttributeTargetSw)),
					TargetHardware:  sanitizeUTF8(wfn.GetString(common.AttributeTargetHw)),
					Other:           sanitizeUTF8(wfn.GetString(common.AttributeOther)),
					Deprecated:      deprecated,
				}
			}
		}
	}

	var converted []CategorizedCpe
	for range cpes {
		cpe := <-resChan
		if cpe != nil {
			converted = append(converted, *cpe)
		}
	}
	return converted
}

// sanitizeUTF8 replaces invalid UTF-8 bytes with the Unicode replacement
// character. go-cpe binds non-ASCII CPE attributes byte by byte, so an escaped
// byte can end up next to a backslash (for example 0x5c 0xc3 0x5c 0xa9 for
// "é"); PostgreSQL rejects such a value for a UTF8 column, which aborts the
// whole insert batch.
func sanitizeUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, string(utf8.RuneError))
}

// VendorProduct :
type VendorProduct struct {
	Vendor  string
	Product string
}
