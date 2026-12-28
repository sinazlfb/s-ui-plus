package sub

import (
	"errors"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"

	"gorm.io/gorm"
)

// loadSubPref reads the choices saved for a subscription. Unknown values are
// ignored, so a corrupt row cannot change the page's language or theme to
// something it has no words or colours for.
func loadSubPref(subId string) (lang string, theme string) {
	if subId == "" {
		return "", ""
	}
	var pref model.SubPref
	err := database.GetDB().Where("sub_id = ?", subId).First(&pref).Error
	if err != nil {
		return "", ""
	}
	if pref.Lang == "fa" || pref.Lang == "en" {
		lang = pref.Lang
	}
	if pref.Theme == "dark" || pref.Theme == "light" {
		theme = pref.Theme
	}
	return lang, theme
}

// saveSubPref stores the choices made on a subscription page. Empty fields
// leave the saved value alone, so changing the theme keeps the language and
// the other way round.
func saveSubPref(subId string, lang string, theme string) error {
	if subId == "" || len(subId) > 255 {
		return nil
	}
	if lang != "fa" && lang != "en" {
		lang = ""
	}
	if theme != "dark" && theme != "light" {
		theme = ""
	}
	if lang == "" && theme == "" {
		return nil
	}
	db := database.GetDB()
	var pref model.SubPref
	err := db.Where("sub_id = ?", subId).First(&pref).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return db.Create(&model.SubPref{SubId: subId, Lang: lang, Theme: theme}).Error
	}
	if err != nil {
		return err
	}
	if lang != "" {
		pref.Lang = lang
	}
	if theme != "" {
		pref.Theme = theme
	}
	return db.Save(&pref).Error
}
