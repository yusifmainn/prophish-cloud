package server

// Campaign list + builder screen (campaigns.html): the page header, the
// create/edit form (basics, authorization, target-group picker, content and
// sending), and the "all campaigns" table. Shared strings (client, status,
// created, cancel, save changes, open, employees count) come from common.*/nav.*.
func init() {
	addMessages(map[string]map[string]string{
		// ---- Page header ----
		"camp.subtitle": {"az": "Simulyasiya kampaniyalarını qurun, işə salın və izləyin.", "en": "Build, launch and track simulation campaigns.", "ru": "Создавайте, запускайте и отслеживайте симуляционные кампании."},

		// ---- Form title ----
		"camp.edit_title": {"az": "Kampaniyanı redaktə et (qaralama)", "en": "Edit campaign (draft)", "ru": "Редактировать кампанию (черновик)"},
		"camp.new_title":  {"az": "Yeni kampaniya", "en": "New campaign", "ru": "Новая кампания"},

		// ---- Prerequisites note (inline links; href kept intact) ----
		"camp.need_intro":    {"az": "Kampaniya qurmaq üçün əvvəlcə lazımdır:", "en": "To build a campaign you first need:", "ru": "Чтобы создать кампанию, сначала нужны:"},
		"camp.need_clients":  {"az": `bir <a href="/clients">müştəri + icazə + qrup</a>`, "en": `a <a href="/clients">client + authorization + group</a>`, "ru": `<a href="/clients">клиент + разрешение + группа</a>`},
		"camp.need_template": {"az": `bir <a href="/templates">email şablonu</a>`, "en": `an <a href="/templates">email template</a>`, "ru": `<a href="/templates">шаблон письма</a>`},
		"camp.need_page":     {"az": `bir <a href="/pages">açılış səhifəsi</a>`, "en": `a <a href="/pages">landing page</a>`, "ru": `<a href="/pages">целевая страница</a>`},
		"camp.need_profile":  {"az": `bir <a href="/profiles">SMTP profili</a>`, "en": `an <a href="/profiles">SMTP profile</a>`, "ru": `<a href="/profiles">SMTP-профиль</a>`},

		// ---- Basics ----
		"camp.sect_basics": {"az": "Əsas", "en": "Basics", "ru": "Основное"},
		"camp.name_label":  {"az": "Kampaniya adı", "en": "Campaign name", "ru": "Название кампании"},
		"camp.name_ph":     {"az": "məs. Q1 maliyyə təlimi", "en": "e.g. Q1 finance training", "ru": "напр. финансовое обучение Q1"},
		"camp.select":      {"az": "— seçin —", "en": "— select —", "ru": "— выберите —"},

		// ---- Authorization ----
		"camp.auth_label":   {"az": "İcazə (RoE)", "en": "Authorization (RoE)", "ru": "Разрешение (RoE)"},
		"camp.auth_expires": {"az": "(bitmə: %s)", "en": "(expires: %s)", "ru": "(истекает: %s)"},
		"camp.filter_hint":  {"az": "Müştəri seçiləndə icazə və qruplar avtomatik ona görə süzülür. İcazəsiz kampaniya göndərilmir.", "en": "When a client is selected, authorizations and groups are filtered to it automatically. A campaign cannot be sent without an authorization.", "ru": "При выборе клиента разрешения и группы фильтруются по нему автоматически. Без разрешения кампания не отправляется."},
		"camp.no_data_pre":  {"az": "Bu müştəri üçün icazə və ya hədəf qrupu yoxdur — əvvəlcə", "en": "This client has no authorization or target group — first add one in", "ru": "У этого клиента нет разрешения или целевой группы — сначала добавьте в разделе"},
		"camp.no_data_post": {"az": " bölməsində əlavə edin.", "en": " section.", "ru": "."},

		// ---- Target groups ----
		"camp.sect_groups":      {"az": "Hədəf qrupları", "en": "Target groups", "ru": "Целевые группы"},
		"camp.no_groups":        {"az": "Qrup yoxdur.", "en": "No groups.", "ru": "Групп нет."},
		"camp.selected_targets": {"az": "Seçilmiş hədəf", "en": "Selected targets", "ru": "Выбранные цели"},
		"camp.employees_word":   {"az": "işçi", "en": "employees", "ru": "сотрудников"},

		// ---- Campaign kind (Local / Public) ----
		"camp.kind_label":       {"az": "Kampaniya növü", "en": "Campaign type", "ru": "Тип кампании"},
		"camp.kind_local":       {"az": "Local", "en": "Local", "ru": "Local"},
		"camp.kind_public":      {"az": "Public", "en": "Public", "ru": "Public"},
		"camp.kind_external":     {"az": "Xarici VPS", "en": "External VPS", "ru": "Внешний VPS"},
		"camp.kind_external_hint": {"az": "Form sizin VPS-də yerləşir (Cloudflare-siz): klik/açılma linkləri birbaşa VPS domeninə gedir, ProPhish hadisələri VPS-dən müntəzəm <b>çəkir</b> (outbound — NAT arxasında da işləyir). Aşağıda VPS-in ünvanını və onun API açarını (VPS-dəki PROPHISH_API_TOKEN ilə eyni) daxil edin. Göndəriş sahələri (parolsuz) da eyni yolla gəlir.", "en": "The form is hosted on your VPS (no Cloudflare): click/open links point straight at the VPS domain and ProPhish periodically <b>pulls</b> the events from it (outbound — works behind NAT). Enter the VPS URL and its API key below (same as PROPHISH_API_TOKEN on the VPS). Submission fields (non-password) arrive the same way.", "ru": "Форма размещена на вашем VPS (без Cloudflare): ссылки клика/открытия ведут прямо на домен VPS, а ProPhish периодически <b>забирает</b> события с него (outbound — работает за NAT). Ниже укажите адрес VPS и его API-ключ (тот же, что PROPHISH_API_TOKEN на VPS). Поля отправки (не-парольные) приходят тем же путём."},
		"camp.vps_url_label":     {"az": "VPS server ünvanı", "en": "VPS server URL", "ru": "Адрес VPS-сервера"},
		"camp.vps_url_hint":      {"az": "Formun yerləşdiyi server, məs. https://form.sizindomen.az. Bu ünvan avtomatik kampaniyanın public base URL-i olur.", "en": "The server hosting the form, e.g. https://form.example.com. It automatically becomes the campaign's public base URL.", "ru": "Сервер с формой, например https://form.example.com. Он автоматически становится public base URL кампании."},
		"camp.vps_token_label":   {"az": "VPS API açarı", "en": "VPS API key", "ru": "API-ключ VPS"},
		"camp.vps_token_ph":      {"az": "VPS-dəki PROPHISH_API_TOKEN ilə eyni", "en": "Same as PROPHISH_API_TOKEN on the VPS", "ru": "Тот же, что PROPHISH_API_TOKEN на VPS"},
		"camp.vps_token_hint":    {"az": "Şifrələnmiş saxlanılır. Redaktə zamanı boş saxlasanız, mövcud açar dəyişməz.", "en": "Stored encrypted. When editing, leave blank to keep the existing key.", "ru": "Хранится зашифрованным. При редактировании оставьте пустым, чтобы сохранить текущий ключ."},
		"camp.kind_local_hint":  {"az": "Klikdən sonra toolun öz açılış səhifəsi göstərilir (klon/kitabxana). Forma varsa göndərmə faktı qeyd olunur — parol saxlanmır, qeyri-parol sahələr (ad, soyad, email) sübut kimi şifrələnmiş saxlanılır.", "en": "On click, a landing page hosted by the tool is shown (clone/library). If it has a form, the fact of submission is recorded — no password is stored; non-password fields (name, surname, email) are stored encrypted as evidence.", "ru": "При клике показывается целевая страница, размещённая в инструменте (клон/библиотека). Если есть форма, фиксируется факт отправки — пароль не сохраняется; не-парольные поля (имя, фамилия, email) хранятся зашифрованными как доказательство."},
		"camp.kind_public_hint": {"az": "Klikdən sonra işçi sizin verdiyiniz real sayta yönləndirilir. Açılış səhifəsi və forma yoxdur — yalnız göndərildi / açıldı / kliklədi izlənir. Xarici VPS-də form varsa, aşağıdakı placeholder-lərlə onu ProPhish-ə bağlaya bilərsiniz.", "en": "On click, the employee is redirected to the real site you provide. No landing page and no form — only sent / opened / clicked are tracked. If your form is hosted on an external VPS, you can link it back to ProPhish with the placeholders below.", "ru": "При клике сотрудник перенаправляется на указанный вами реальный сайт. Нет целевой страницы и формы — отслеживаются только отправлено / открыто / кликнуто. Если форма размещена на внешнем VPS, её можно связать с ProPhish через плейсхолдеры ниже."},
		"camp.external_form_hint": {"az": "Xarici VPS-də form üçün daha sadə yol: yuxarıda <b>«Xarici VPS»</b> rejimini seçin — ünvan və API açarı birbaşa formada soruşulur. Əlavə olaraq, redirect URL-də <code>{{.Token}}</code> və <code>{{.BaseURL}}</code> placeholder-ləri dəstəklənir.", "en": "A simpler way to use an externally hosted VPS form: select the <b>«External VPS»</b> mode above — the URL and API key are asked for right in the form. Additionally, the redirect URL supports the <code>{{.Token}}</code> and <code>{{.BaseURL}}</code> placeholders.", "ru": "Более простой способ использовать форму на внешнем VPS: выберите режим <b>«Внешний VPS»</b> выше — адрес и API-ключ запрашиваются прямо в форме. Дополнительно в redirect URL поддерживаются плейсхолдеры <code>{{.Token}}</code> и <code>{{.BaseURL}}</code>."},
		"camp.real_url_label":   {"az": "Real sayt URL-i", "en": "Real site URL", "ru": "URL реального сайта"},
		"camp.real_url_hint":    {"az": "Klikdən sonra işçi bu ünvana yönləndirilir. http:// və ya https:// ilə başlamalıdır. Email-dəki link yenə izləmə linkidir (tunel/host), bu URL deyil.", "en": "After the click the employee is redirected here. Must start with http:// or https://. The link in the email is still the tracking link (tunnel/host), not this URL.", "ru": "После клика сотрудник перенаправляется сюда. Должен начинаться с http:// или https://. Ссылка в письме — это по-прежнему отслеживаемая ссылка (туннель/хост), а не этот URL."},
		"camp.track_opens_label": {"az": "Açılma izləməsi (tracking pixel)", "en": "Open tracking (tracking pixel)", "ru": "Отслеживание открытий (пиксель)"},		"camp.track_opens_hint":  {"az": "Mailə 1x1 şəkil əlavə olunur; alıcı maili açanda \"açıldı\" qeyd olunur. Söndürsəniz yalnız klik izlənir (məs. security gateway şəkilləri öncədən yükləyən mühitdə).", "en": "A 1x1 image is added to the email; when the recipient opens it, an \"opened\" event is recorded. If disabled, only clicks are tracked (e.g. where security gateways pre-fetch images).", "ru": "В письмо добавляется картинка 1x1; при открытии письма записывается событие «открыто». Если выключено, отслеживаются только клики (например, когда шлюз безопасности предварительно загружает изображения)."},
		"camp.type_col":         {"az": "Növ", "en": "Type", "ru": "Тип"},

		// ---- Delivery trust mode (allowlisted vs scanned sender) ----
		// ---- Delivery route + trust mode (the 4-mode delivery matrix) ----
		"camp.route_q":                 {"az": "Çatdırılma yolu", "en": "Delivery path", "ru": "Путь доставки"},
		"camp.route_internal":          {"az": "Daxildən daxilə", "en": "Internal to internal", "ru": "Внутри организации"},
		"camp.route_internal_hint":     {"az": "Göndərici və alıcı eyni poçt mühitindədir; çatdırılma saniyələr içindədir. Untrusted halda skaner pəncərələri qısadır (5s/5s) ki, real açılmalar atılmasın.", "en": "Sender and recipient share one mail environment; delivery takes seconds. Untrusted mode uses SHORT scanner windows (5s/5s) so genuine opens are not discarded.", "ru": "Отправитель и получатель в одной почтовой среде; доставка занимает секунды. В недоверенном режиме окна короткие (5s/5s), чтобы реальные открытия не отбрасывались."},
		"camp.route_external":          {"az": "Xaricdən daxilə", "en": "External to internal", "ru": "Снаружи в организацию"},
		"camp.route_external_hint":     {"az": "Məktub xarici SMTP relay/gateway üzərindən gedir; çatdırılma daha uzun çəkir. Untrusted halda pəncərələr uzundur (15s/10s) ki, canary-siz çatdırılma prefetch-ləri skaner kimi tutulsun.", "en": "The message crosses an external SMTP relay/gateway; delivery is slower. Untrusted mode uses LONG windows (15s/10s) so delivery-time prefetch without a canary probe is still caught.", "ru": "Письмо проходит через внешнее SMTP-реле/шлюз; доставка медленнее. В недоверенном режиме окна длинные (15s/10s), чтобы предзагрузка при доставке без canary-ссылки отбрасывалась."},
		"camp.delivery_trust_q":        {"az": "Poçt təhlükəsizlik yoxlaması — göndərici etibarlıdırmı?", "en": "Mail security checks — is the sender trusted?", "ru": "Проверки почтовой безопасности — отправитель в исключениях?"},
		"camp.delivery_untrusted":    {"az": "Yoxlanılır (gateway/skaner var)", "en": "Scanned (gateway/scanner present)", "ru": "Проверяется (шлюз/сканер есть)"},
		"camp.delivery_untrusted_hint": {"az": "Canary link əlavə olunur və skaner filtri işləyir (User-Agent + çatdırılma yolundan asılı vaxt pəncərələri + 2 saniyəlik gözləmə). Skaner zərbələri real istifadəçidən ayrılır; ilkin açılma/klik süzülə bilər.", "en": "A canary link is injected and the scanner filter applies (User-Agent + route-dependent time windows + 2s race wait). Scanner hits are separated from real users; the first open/click may be filtered.", "ru": "Добавляется canary-ссылка и работает фильтр сканера (User-Agent + зависящие от пути окна + ожидание 2 с). Удары сканера отделяются от реальных пользователей; первое открытие/клик может быть отфильтрован."},
		"camp.delivery_trusted":      {"az": "Etibarlı (allowlist edilib)", "en": "Trusted (allowlisted)", "ru": "Доверенный (в исключениях)"},
		"camp.delivery_trusted_hint": {"az": "Canary-siz göndərilir; ilk açılma və ilk klik birbaşa sayılır — vaxt pəncərələri və canary sönülüdür. Məlum skaner infrastrukturunun IP-ləri (məs. Microsoft Azure) və bot User-Agent-ləri yenə də süzülür, ona görə 'açıldı/klikləndi' = insan hərəkəti. Şəkillər bloklanan mühitdə 'açıldı' yalnız təsvirlər yüklənəndə düşür.", "en": "Sent without the canary; the first open and first click count directly — windows and canary are off. Known scanner-infrastructure IPs (e.g. Microsoft Azure) and bot User-Agents are still filtered, so 'opened/clicked' mean human actions. Where images are blocked, 'opened' only registers when images are downloaded.", "ru": "Отправка без canary; первое открытие и первый клик считаются напрямую — окна и canary отключены. IP-адреса известной инфраструктуры сканеров (напр. Microsoft Azure) и боты User-Agent всё равно фильтруются, так что «открыто/клик» = действия человека. Если изображения блокируются, «открыто» фиксируется только при их загрузке."},

		// ---- Content and sending ----
		"camp.sect_content": {"az": "Məzmun və göndərmə", "en": "Content and sending", "ru": "Содержание и отправка"},

		// ---- Listener location (tracking links) ----
		"camp.sect_delivery":        {"az": "İzləmə linkləri", "en": "Tracking links", "ru": "Отслеживаемые ссылки"},
		"camp.listener_q":           {"az": "Listener harada olsun?", "en": "Where should the listener run?", "ru": "Где разместить слушатель?"},
		"camp.listener_host":        {"az": "Hazırki hostda", "en": "On this host", "ru": "На текущем хосте"},
		"camp.listener_host_hint":   {"az": "Əlçatan public/LAN IP olduqda — linklər birbaşa bu serverə işarə edir. Qeyd: açılma (opened) yalnız şəkli yükləyən klientlərdə düşür; webmail və daxili IP üçün etibarlı açılma izləməsinə gateway seçin.", "en": "When the host has a reachable public/LAN IP — links point directly to this server. Note: opens only register in clients that load images; for webmail or a private IP, use the gateway for reliable open tracking.", "ru": "Когда у хоста доступный публичный/LAN IP — ссылки указывают прямо на этот сервер. Примечание: открытия фиксируются только в клиентах, загружающих изображения; для веб-почты или частного IP используйте шлюз для надёжного отслеживания открытий."},
		"camp.listener_cf":          {"az": "Cloudflare gateway vasitəsilə", "en": "Via Cloudflare gateway", "ru": "Через шлюз Cloudflare"},
		"camp.listener_cf_hint":     {"az": "Private IP olduqda tövsiyə olunur. Hər kampaniya üçün YENİ tunnel avtomatik açılır. Qeyd: tunnel yenidən başladılanda URL dəyişir — köhnə linklər ölür.", "en": "Recommended when behind a private IP. A NEW tunnel is opened automatically per campaign. Note: when the tunnel restarts, the URL changes — old links die.", "ru": "Рекомендуется при частном IP. Для каждой кампании автоматически открывается НОВЫЙ туннель. Внимание: при перезапуске URL меняется — старые ссылки перестают работать."},
		"camp.listener_custom":      {"az": "Xüsusi URL", "en": "Custom URL", "ru": "Свой URL"},
		"camp.listener_custom_hint": {"az": "Öz domemniz/reverse proxy-niz varsa — təkmil istifadəçilər üçün", "en": "If you have your own domain/reverse proxy — for advanced users", "ru": "Если у вас свой домен/reverse proxy — для продвинутых"},
		"camp.recommended":          {"az": "Tövsiyə olunur", "en": "Recommended", "ru": "Рекомендуется"},
		"camp.listener_label":       {"az": "Listener", "en": "Listener", "ru": "Слушатель"},
		"camp.mode_host":            {"az": "Hazırki host", "en": "This host", "ru": "Текущий хост"},
		"camp.mode_cf":              {"az": "Cloudflare gateway", "en": "Cloudflare gateway", "ru": "Шлюз Cloudflare"},
		"camp.mode_custom":          {"az": "Xüsusi URL", "en": "Custom URL", "ru": "Свой URL"},
		"camp.public_url_label":     {"az": "Public URL", "en": "Public URL", "ru": "Публичный URL"},
		"camp.public_url_hint":      {"az": "İzləmə linkləri bu ünvanla qurulur. http:// və ya https:// ilə başlamalıdır.", "en": "Tracking links are built with this URL. It must start with http:// or https://.", "ru": "Отслеживаемые ссылки строятся на этом URL. Должен начинаться с http:// или https://."},

		// ---- Per-campaign quick tunnel ----
		"camp.tunnel_label":        {"az": "Hər kampaniya üçün yeni gateway (tunnel) yarat", "en": "Create a new gateway (tunnel) per campaign", "ru": "Создавать новый шлюз (туннель) для каждой кампании"},
		"camp.tunnel_hint":         {"az": "Avtomatik pulsuz Cloudflare tunnel açılır. Qeyd: tunnel yenidən başladılanda URL dəyişir — köhnə linklər ölür.", "en": "A free Cloudflare tunnel is opened automatically. Note: when the tunnel restarts, the URL changes — old links die.", "ru": "Автоматически открывается бесплатный Cloudflare-туннель. Внимание: при перезапуске туннеля URL меняется — старые ссылки перестают работать."},
		"camp.tunnel_managed_note": {"az": "Bu kampaniyanın linkləri avtomatik idarə olunan tunnel ilə qurulur — URL əl ilə dəyişmir.", "en": "This campaign's links are built from an automatically managed tunnel — the URL cannot be edited manually.", "ru": "Ссылки этой кампании строятся через автоматически управляемый туннель — URL нельзя изменить вручную."},
		"camp.tunnel_live":         {"az": "Tunnel aktivdir", "en": "Tunnel is live", "ru": "Туннель активен"},
		"camp.tunnel_starting":     {"az": "Tunnel hazırlanır…", "en": "Tunnel is starting…", "ru": "Туннель запускается…"},
		"camp.tunnel_note":         {"az": "Sürətli tunnel URL-i yenidən başladılmada dəyişir — göndərilmiş köhnə linklər ölür.", "en": "The quick-tunnel URL changes on restart — previously sent links die.", "ru": "URL быстрого туннеля меняется при перезапуске — отправленные ссылки перестают работать."},
		"camp.template_label":      {"az": "Email şablonu", "en": "Email template", "ru": "Шаблон письма"},
		"camp.page_label":          {"az": "Açılış səhifəsi", "en": "Landing page", "ru": "Целевая страница"},
		"camp.smtp_label":          {"az": "SMTP profili", "en": "SMTP profile", "ru": "SMTP-профиль"},
		"camp.create_draft":        {"az": "Kampaniya yarat (qaralama)", "en": "Create campaign (draft)", "ru": "Создать кампанию (черновик)"},

		// ---- All campaigns table ----
		"camp.all_title": {"az": "Bütün kampaniyalar", "en": "All campaigns", "ru": "Все кампании"},
		"camp.empty":     {"az": "Hələ kampaniya yoxdur. Yuxarıdan birincini yaradın.", "en": "No campaigns yet. Create the first one above.", "ru": "Кампаний пока нет. Создайте первую выше."},
	})
}
