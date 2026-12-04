package server

// Template & landing-page library (library.html) and its nav entry / flashes.
func init() {
	addMessages(map[string]map[string]string{
		"nav.library": {"az": "Kitabxana", "en": "Library", "ru": "Библиотека"},

		"lib.title": {"az": "Şablon kitabxanası", "en": "Template library", "ru": "Библиотека шаблонов"},
		"lib.subtitle": {
			"az": "Real brend giriş səhifələrinə birebir bənzəyən hazır dəstlər. «İstifadə et» ilə redaktə oluna bilən açılış səhifəsi və email şablonuna çevrilir.",
			"en": "Ready-made kits that faithfully mirror real brand sign-in pages. «Use» turns one into an editable landing page and email template.",
			"ru": "Готовые наборы, точно повторяющие реальные страницы входа брендов. «Использовать» создаёт редактируемую целевую страницу и шаблон письма.",
		},
		"lib.privacy_note": {
			"az": "Bütün səhifələr formaları <code>{{.SubmitURL}}</code>-ə göndərir — parol sahələri <strong>oxunmur və saxlanmır</strong>; qeyri-parol sahələr (ad, soyad, email) sübut kimi şifrələnmiş saxlanılır.",
			"en": "Every page posts its form to <code>{{.SubmitURL}}</code> — password fields are <strong>never read or stored</strong>; non-password fields (name, surname, email) are stored encrypted as evidence.",
			"ru": "Каждая страница отправляет форму на <code>{{.SubmitURL}}</code> — поля пароля <strong>не читаются и не сохраняются</strong>; не-парольные поля (имя, фамилия, email) хранятся зашифрованными как доказательство.",
		},
		"lib.badge_email":   {"az": "+ email şablonu", "en": "+ email template", "ru": "+ шаблон письма"},
		"lib.cat_login":     {"az": "Giriş səhifəsi", "en": "Login page", "ru": "Страница входа"},
		"lib.cat_document":  {"az": "Sənəd paylaşımı", "en": "Document share", "ru": "Доступ к документу"},
		"lib.cat_notice":    {"az": "Bildiriş portalı", "en": "Notice portal", "ru": "Портал уведомлений"},
		"lib.preview_page":  {"az": "Səhifəyə bax", "en": "Preview page", "ru": "Просмотр страницы"},
		"lib.preview_email": {"az": "Məktuba bax", "en": "Preview email", "ru": "Просмотр письма"},
		"lib.use_btn":       {"az": "İstifadə et", "en": "Use", "ru": "Использовать"},
		"lib.empty":         {"az": "Kitabxana boşdur.", "en": "The library is empty.", "ru": "Библиотека пуста."},
		"lib.goto": {
			"az": "Sıfırdan yazmaq istəmirsiniz? Hazır brend şablonları üçün → <a href=\"/library\">Kitabxana</a>",
			"en": "Don't want to start from scratch? Ready-made brand kits → <a href=\"/library\">Library</a>",
			"ru": "Не хотите начинать с нуля? Готовые наборы брендов → <a href=\"/library\">Библиотека</a>",
		},

		// Flash toasts assembled with s.tf (one %s = the kit name).
		"lib.flash_used_both": {
			"az": "«%s» kitabxanadan əlavə edildi: açılış səhifəsi və email şablonu yaradıldı.",
			"en": "«%s» added from the library: a landing page and an email template were created.",
			"ru": "«%s» добавлено из библиотеки: созданы целевая страница и шаблон письма.",
		},
		"lib.flash_used_page": {
			"az": "«%s» açılış səhifəsi kitabxanadan əlavə edildi.",
			"en": "«%s» landing page was added from the library.",
			"ru": "Целевая страница «%s» добавлена из библиотеки.",
		},
		"lib.flash_used_tpl": {
			"az": "«%s» email şablonu kitabxanadan əlavə edildi (açılış səhifəsi yoxdur — public kampaniya üçün nəzərdə tutulub).",
			"en": "«%s» email template was added from the library (no landing page — meant for a public campaign).",
			"ru": "Шаблон письма «%s» добавлен из библиотеки (целевая страница не нужна — для публичной кампании).",
		},

		// Audit-log label for the "Use" action.
		"action.library.use": {"az": "Kitabxanadan əlavə", "en": "Added from library", "ru": "Добавлено из библиотеки"},
	})
}
