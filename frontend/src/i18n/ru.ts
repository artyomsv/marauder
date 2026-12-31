const ru: Record<string, string> = {
  // App-wide
  "app.name": "marauder",
  "app.tagline": "self-hosted автоматизация торрентов",

  // Auth
  "login.welcome": "С возвращением",
  "login.subtitle":
    "Войдите в свой экземпляр, чтобы управлять отслеживаемыми темами.",
  "login.username": "Имя пользователя",
  "login.password": "Пароль",
  "login.signIn": "Войти",
  "login.or": "или",
  "login.signInOIDC": "Войти через Keycloak",
  "login.legal":
    "Войдя в систему, вы соглашаетесь с тем, что несёте полную ответственность за контент, который отслеживаете. Marauder не размещает никакого контента.",
  "login.signOut": "Выйти",

  // Nav
  "nav.dashboard": "Главная",
  "nav.topics": "Темы",
  "nav.clients": "Клиенты",
  "nav.accounts": "Аккаунты",
  "nav.notifiers": "Уведомления",
  "nav.system": "Система",
  "nav.audit": "Журнал аудита",
  "nav.integrations": "Интеграции",
  "nav.settings": "Настройки",
  "nav.menu": "Меню",
  "nav.openMenu": "Открыть меню",
  "nav.closeMenu": "Закрыть меню",

  // Dashboard
  "dashboard.section": "обзор",
  "dashboard.title": "Снова рады вас видеть.",
  "dashboard.subtitle":
    "Вот что Marauder отслеживал, пока вас не было.",
  "dashboard.tile.active": "Активные темы",
  "dashboard.tile.updates24h": "Обновления за 24 ч",
  "dashboard.tile.errored": "С ошибками",
  "dashboard.tile.totalTracked": "Всего отслеживается",
  "dashboard.recentActivity": "Недавняя активность",
  "dashboard.recentActivity.subtitle": "Последние 10 обновлённых тем",
  "dashboard.empty.title": "Тем пока нет",
  "dashboard.empty.body":
    "Перейдите на вкладку «Темы» и вставьте ссылку на тему или magnet-ссылку.",

  // Topics
  "topics.section": "список наблюдения",
  "topics.title": "Темы",
  "topics.subtitle": "Все URL, которые Marauder активно отслеживает.",
  "topics.add": "Добавить тему",
  "topics.empty.title": "Тем пока нет",
  "topics.empty.body":
    "Вставьте ссылку на тему трекера, magnet-ссылку или URL .torrent-файла.",
  "topics.empty.cta": "Добавить первую тему",
  "topics.add.title": "Добавить новую тему",
  "topics.add.url": "URL или magnet-ссылка",
  "topics.search.tab": "Поиск по трекерам",
  "topics.search.byUrl": "По ссылке",
  "topics.search.placeholder": "Поиск релизов по вашим трекерам…",
  "topics.search.button": "Найти",
  "topics.search.failed": "Поиск не удался. Попробуйте ещё раз.",
  "topics.search.noResults": "Ничего не найдено",
  "topics.search.needsAccount": "нужен аккаунт трекера — добавьте его в разделе «Аккаунты»",
  "topics.search.loginFailed": "не удалось войти на трекер — проверьте аккаунт в разделе «Аккаунты»",
  "topics.search.solverMissing":
    "обходчик Cloudflare не настроен — этому трекеру он необходим; с аккаунтом всё в порядке",
  "topics.search.solverDown":
    "обходчик Cloudflare не отвечает — трекер и аккаунт в порядке",
  "topics.search.trackerFailed": "поиск на этом трекере не удался",
  "topics.search.coverage": "Поиск по:",
  "topics.add.urlPlaceholder":
    "magnet:?xt=urn:btih:... или https://tracker.example.com/.../file.torrent",
  "topics.add.displayName": "Отображаемое имя (необязательно)",
  "topics.add.displayNamePlaceholder": "Оставьте пустым для автоопределения",
  "topics.add.cancel": "Отмена",
  "topics.add.submit": "Добавить тему",
  "topics.col.checked": "проверено",
  "topics.col.updated": "обновлено",
  // Понятные сообщения об ошибках проверки по коду last_error_code.
  "topics.error.timeout":
    "Трекер не ответил вовремя — возможно, он временно недоступен. Повтор автоматически.",
  "topics.error.unreachable":
    "Не удалось подключиться к трекеру — возможно, он недоступен или блокирует запросы. Повтор автоматически.",
  "topics.error.auth":
    "Ошибка входа или сессия истекла — проверьте учётные данные этого трекера.",
  "topics.error.cloudflare":
    "Cloudflare заблокировал запрос до трекера — учётные данные в порядке. Обходчик получил разрешение, но трекер его отклонил: обходчик должен выходить в интернет с того же публичного IP, что и Marauder.",
  "topics.error.solverMissing":
    "Обходчик Cloudflare не настроен, а без него этот трекер недоступен. Запустите контейнер FlareSolverr и укажите его адрес в MARAUDER_FLARESOLVERR_URL.",
  "topics.error.solver":
    "Обходчик Cloudflare недоступен или не ответил вовремя — сам трекер, скорее всего, доступен. Проверки будут повторяться.",
  "topics.error.parse":
    "Не удалось прочитать страницу трекера — возможно, изменилась её разметка.",
  "topics.error.pluginMissing":
    "Этот трекер не поддерживается текущей версией Marauder.",
  "topics.error.client":
    "Не удалось подключиться к торрент-клиенту — проверьте, что он запущен и доступен из Marauder. С трекером всё в порядке.",
  "topics.error.internal":
    "Marauder не смог сохранить или загрузить данные этой темы — с трекером всё в порядке. Повтор автоматически.",

  // Clients
  "clients.section": "доставка",
  "clients.title": "Клиенты",
  "clients.subtitle":
    "Куда Marauder отправляет торренты при обновлении темы.",
  "clients.add": "Добавить клиента",
  "clients.empty.title": "Клиентов пока нет",
  "clients.empty.body":
    "Добавьте торрент-клиент (qBittorrent, Transmission, Deluge или папку загрузки), чтобы Marauder было куда отправлять обновления.",
  "clients.empty.cta": "Добавить первого клиента",
  "clients.testConnection": "Проверить соединение",
  "clients.add.title": "Добавить торрент-клиент",
  "clients.add.plugin": "Плагин",
  "clients.add.displayName": "Отображаемое имя",
  "clients.add.displayNamePlaceholder": "напр. Гостиная qBit",
  "clients.add.useDefault": "Использовать по умолчанию для новых тем",
  "clients.add.cancel": "Отмена",
  "clients.add.submit": "Проверить и сохранить",
  "clients.badge.default": "по умолчанию",

  // Credentials — интерактивный вход с капчей
  "credentials.captchaTitle": "Введите код с картинки",
  "credentials.captchaPlaceholder": "Код с картинки",
  "credentials.captchaImageAlt": "Изображение капчи",
  "credentials.captchaRefresh": "Обновить код",
  "credentials.captchaIncorrect": "Неверный код, попробуйте ещё раз",
  "credentials.captchaSubmit": "Проверить и сохранить",
  "credentials.captchaCancel": "Отмена",
  "credentials.sessionExpired": "Сессия истекла",
  "credentials.reauthenticate": "Повторная авторизация",
  "credentials.unverified":
    "Сохранено, но вход не подтверждён — плагин этого трекера не умеет проверять сессию.",
  "credentials.unverifiedShort": "Вход не подтверждён",
  "credentials.testPending": "Проверка входа",
  "credentials.testVerified": "Вход подтверждён",
  "credentials.testFailed": "Ошибка входа",

  // Settings
  "integrations.kicker": "подключения",
  "integrations.title": "Интеграции",
  "integrations.blurb": "Подключение Marauder к внешним сервисам, таким как Sonarr.",
  "settings.kicker": "настройки",
  "settings.title": "Настройки",
  "settings.blurb": "Персонализируйте внешний вид Marauder, управляйте аккаунтом и просматривайте сведения о сборке.",
  "settings.appearance.title": "Внешний вид",
  "settings.appearance.blurb": "Тема, язык и плотность таблиц сохраняются локально в этом браузере.",
  "settings.appearance.theme": "Тема",
  "settings.appearance.themeLight": "Светлая",
  "settings.appearance.themeDark": "Тёмная",
  "settings.appearance.language": "Язык",
  "settings.appearance.density": "Плотность таблиц",
  "settings.appearance.densityComfortable": "Комфортная",
  "settings.appearance.densityCompact": "Плотная",
  "settings.account.title": "Аккаунт",
  "settings.account.blurb": "Локальные учётные данные Marauder. OIDC-пользователи входят через свой провайдер.",
  "settings.account.username": "Имя пользователя",
  "settings.account.email": "Почта",
  "settings.account.changePassword": "Сменить пароль",
  "settings.account.currentPassword": "Текущий пароль",
  "settings.account.newPassword": "Новый пароль",
  "settings.account.confirmPassword": "Повторите новый пароль",
  "settings.account.savePassword": "Обновить пароль",
  "settings.account.saving": "Сохранение...",
  "settings.account.passwordChanged": "Пароль обновлён.",
  "settings.account.passwordMismatch": "Новый пароль и подтверждение не совпадают.",
  "settings.account.passwordTooShort": "Новый пароль должен содержать не менее 8 символов.",
  "settings.account.signOut": "Выйти",
  "settings.about.title": "О программе",
  "settings.about.blurb": "Метаданные сборки и ссылки на проект.",
  "settings.about.version": "Версия",
  "settings.about.license": "Лицензия",
  "settings.about.links": "Ссылки",
  "settings.sonarr.title": "Интеграция с Sonarr",
  "settings.sonarr.blurb":
    "Marauder автоматически берёт на контроль обновляемые темы форум-трекеров, которые скачал Sonarr (RuTracker, Kinozal, …). Добавьте по одному экземпляру на каждый Sonarr — например, отдельно для сериалов и для аниме. Только для администратора.",
  "settings.sonarr.name": "Название",
  "settings.sonarr.namePlaceholder": "напр. Сериалы, Аниме",
  "settings.sonarr.enabled": "Включить интеграцию",
  "settings.sonarr.url": "URL Sonarr",
  "settings.sonarr.apiKey": "API-ключ",
  "settings.sonarr.apiKeySet": "Ключ сохранён — оставьте пустым, чтобы не менять.",
  "settings.sonarr.pollInterval": "Интервал опроса (секунды)",
  "settings.sonarr.allowedTrackers": "Разрешённые трекеры",
  "settings.sonarr.allowedTrackersHint":
    "Не отмечайте ничего, чтобы разрешить все поддерживаемые трекеры.",
  "settings.sonarr.defaultClient": "Клиент загрузки по умолчанию",
  "settings.sonarr.defaultClientNone": "Нет (использовать клиент по умолчанию)",
  "settings.sonarr.defaultCategory": "Категория по умолчанию",
  "settings.sonarr.categoryHintSuggestions":
    "Выберите существующую категорию клиента или «Своя…», чтобы ввести свою.",
  "settings.sonarr.categoryHintFree": "Вкладывается в базовую папку загрузки клиента.",
  "settings.sonarr.defaultDownloadDir": "Папка загрузки по умолчанию",
  "settings.sonarr.updateExisting": "Приводить существующие темы к этим значениям",
  "settings.sonarr.normalizeTitle": "Новые темы: давать торрентам имена, понятные Sonarr",
  "settings.sonarr.normalizeTitleHint":
    "Для тем, которые этот Sonarr создаст с этого момента. Меняется только имя торрента в клиенте, файлы сохраняют свои имена. Для существующей темы включите это в её карточке редактирования.",
  "settings.sonarr.importHelp": "Помогать с заблокированным импортом",
  "settings.sonarr.importHelpHint":
    "Если этот Sonarr заблокировал загрузку связанной темы, Marauder сообщает ему, какой серией является каждый файл, и просит импортировать их. Только для файлов с ясными номерами серий и только если Sonarr не возражает.",
  "settings.sonarr.cleanup": "Очищать темы, когда сериал удалён из Sonarr",
  "settings.sonarr.cleanupHint":
    "Действует для всех тем, связанных с сериалами этого экземпляра. Marauder ждёт указанный срок, затем удаляет тему или ставит её на паузу. Торренты и файлы остаются.",
  "settings.sonarr.cleanupDays": "Срок ожидания (дни)",
  "settings.sonarr.cleanupAction": "После срока ожидания",
  "settings.sonarr.cleanupActionDelete": "Удалить тему",
  "settings.sonarr.cleanupActionPause": "Поставить тему на паузу",
  "settings.sonarr.lastSeen": "Последний опрос",
  "settings.sonarr.test": "Проверить подключение",
  "settings.sonarr.testing": "Проверка…",
  "settings.sonarr.testOk": "Подключено к Sonarr",
  "settings.sonarr.testFailed": "Не удалось подключиться",
  "settings.sonarr.toggleFailed": "Не удалось изменить состояние экземпляра",
  "settings.sonarr.deleteFailed": "Не удалось удалить экземпляр",
  "settings.sonarr.save": "Сохранить",
  "settings.sonarr.saving": "Сохранение…",
  "settings.sonarr.saved": "Настройки сохранены.",
  "settings.sonarr.cancel": "Отмена",
  "settings.sonarr.instances.add": "Добавить экземпляр",
  "settings.sonarr.instances.addTitle": "Новый экземпляр Sonarr",
  "settings.sonarr.instances.empty": "Пока нет экземпляров Sonarr. Добавьте один, чтобы начать авто-мониторинг загрузок.",
  "settings.sonarr.status.active": "Активен",
  "settings.sonarr.status.paused": "Пауза",
  "settings.sonarr.status.draft": "Черновик",
  "settings.sonarr.actions.edit": "Изменить экземпляр",
  "settings.sonarr.actions.delete": "Удалить экземпляр",
  "settings.sonarr.actions.enable": "Включить",
  "settings.sonarr.actions.disable": "Выключить",
  // Значения по умолчанию для новых тем (для всего экземпляра, только админ).
  "common.on": "Вкл.",
  "common.off": "Выкл.",
  "settings.sonarr.defaultReplaceOnUpdate": "Заменять предыдущую версию по умолчанию",
  "settings.sonarr.defaultReplaceDeleteData": "Удалять старые файлы по умолчанию",
  "settings.sonarr.useGlobalDefault": "Использовать общую настройку",
  "settings.sonarr.useGlobalDefaultCurrent": "Использовать общую настройку (сейчас: {value})",
  "settings.topicDefaults.replaceHelp": "Новые темы заменяют предыдущий торрент при обновлении. В каждой теме это можно переопределить.",
  "settings.topicDefaults.deleteDataHelp": "Для сезонных сборников Sonarr, использующих ту же папку, отключите удаление, чтобы новый торрент использовал уже скачанные файлы.",
  "settings.topicDefaults.intervalHelp": "Как часто проверяются новые темы. В каждой теме это можно переопределить.",
  "settings.topicDefaults.title": "Настройки тем по умолчанию",
  "settings.topicDefaults.blurb":
    "С чем создаются новые темы. Существующие темы сохраняют свои настройки.",
  "settings.topicDefaults.help":
    "Новые темы по умолчанию следуют за заголовком на трекере. Переключатель в каждой теме может переопределить это.",
  "settings.topicDefaults.saveFailed": "Не удалось сохранить",
  "settings.topicDefaults.loadFailed":
    "Не удалось прочитать сохранённое значение, поэтому показать или изменить его пока нельзя.",
  "settings.topicDefaults.retry": "Повторить",
  "settings.domains.title": "Домены трекеров",
  "settings.domains.blurb":
    "Переопределите домен, который использует каждый трекер, и добавьте дополнительные зеркала на случай, если основной домен заблокирован.",
  "settings.domains.instanceWideNote": "Действует для всего экземпляра. Только для администратора.",
  "settings.domains.defaultSuffix": "(по умолчанию)",
  "settings.domains.addLabel": "Добавить зеркало",
  "settings.domains.addPlaceholder": "mirror.example.com",
  "settings.domains.addButton": "Добавить",
  "settings.domains.invalidHostname": "Некорректное имя хоста",
  "settings.domains.duplicateHostname": "Этот домен уже в списке",
  "settings.domains.test": "Проверить",
  "settings.domains.testOk": "Доступен",
  "settings.domains.testFail": "Недоступен",
  "settings.domains.saveFailed": "Не удалось сохранить",
  "settings.domains.remove": "Удалить {domain}",
  "settings.domains.summary": "{overridden} из {total} переопределены",
  "settings.domains.activeLabel": "Активный домен",
  "settings.domains.mirrorsLabel": "Зеркала",
  "settings.domains.usingDefault": "Домен по умолчанию",
  "settings.domains.overridden": "Переопределён",
  "settings.domains.singleDomainHint": "Известен только один домен — добавьте зеркало для переключения.",

  // Topic live check status (fed by SSE check.* events)
  "topics.check.checking": "Проверка…",
  "topics.check.error": "Ошибка проверки",
  "topics.check.next": "Следующая проверка {time}",

  // Topic delivery status
  "topics.delivery.delivered": "Доставлено",
  "topics.delivery.downloading": "Загружается",
  "topics.delivery.finished": "Завершено",
  "topics.delivery.count": "Доставлено: {n}",
  "topics.delivery.season": "Сезон {n}",
  "topics.delivery.episode": "E{n}",
  "topics.delivery.episodeRange": "{first}–{last}",
  "topics.delivery.episodeList": "{list}, {next}",
  "topics.delivery.reissued": "{n} версии · трекер перевыпустил торрент · последняя {date}",
  "topics.delivery.deliveredOn": "доставлено {date}",
  "topics.delivery.copy": "Скопировать метку",
  "topics.delivery.copied": "Скопировано",

  // Панель массовых действий (появляется при выборе одной или нескольких тем)
  "topics.bulk.selected": "Выбрано: {count}",
  "topics.bulk.pause": "Приостановить",
  "topics.bulk.resume": "Возобновить",
  "topics.bulk.reset": "Сбросить",
  "topics.bulk.recheck": "Проверить сейчас",
  "topics.bulk.delete": "Удалить",
  "topics.bulk.confirmDelete": "Удалить тем: {count}?",
  "topics.bulk.yes": "Да",
  "topics.bulk.no": "Нет",
  "topics.bulk.clear": "Снять выбор",

  // Действие строки: немедленная проверка вне расписания темы
  "topics.recheck": "Проверить сейчас",
  "topics.actions.menu": "Действия с темой",
  "topics.actions.edit": "Изменить",
  "topics.actions.reset": "Сбросить",
  "topics.actions.delete": "Удалить",
  "topics.actions.confirmDelete": "Подтвердить удаление",
  "topics.actions.diagnostics": "HTML страницы для отчёта",

  // Export the tracker page a check reads, for bug reports (issue #186).
  "topics.diagnostics.title": "HTML страницы для отчёта",
  "topics.diagnostics.explain":
    "Загружает эту страницу трекера заново, прямо сейчас, так же как её читает проверка, и оставляет только те части, которые читает парсер Marauder. Трекеры могут отдавать разную разметку разным аккаунтам, поэтому ваша копия может быть единственным способом воспроизвести ошибку разбора.",
  "topics.diagnostics.fetch": "Загрузить страницу",
  "topics.diagnostics.fetching": "Загрузка…",
  "topics.diagnostics.anonymous": "загружено без аккаунта",
  "topics.diagnostics.includes": "В файле только эти части страницы:",
  "topics.diagnostics.notFound": "нет на этой странице",
  "topics.diagnostics.warning":
    "Остальная часть страницы не включена. Внутри этих частей идентификаторы сессии, ключи и ваше имя пользователя на трекере заменены этой меткой. Пожалуйста, просмотрите файл перед публикацией — мы не можем знать все секреты, которые трекер помещает на страницу:",
  "topics.diagnostics.download": "Скачать .html",
  "topics.diagnostics.copy": "Копировать",
  "topics.diagnostics.copied": "Скопировано",
  "topics.diagnostics.close": "Закрыть",

  // Сброс темы (сброс доставок/прогресса/ошибок, повторная проверка с нуля)
  "topics.reset.title": "Сбросить «{name}»",
  "topics.reset.titleBulk": "Сбросить тем: {count}",
  "topics.reset.body":
    "Удаляет записи о загрузках, прогресс по сериям и состояние ошибки, затем сразу проверяет тему заново, чтобы текущий выпуск считался новым. Темы с загрузкой скачают его снова. Темы «только уведомления» обнаружат его молча, если не включено уведомление о выпуске, который уже есть. Настройки и история событий сохраняются. Приостановленная тема останется приостановленной.",
  "topics.reset.deleteData": "Также удалить скачанные файлы из клиента",
  "topics.reset.confirm": "Сбросить",
  "topics.reset.cancel": "Отмена",
  "topics.reset.pending": "Сброс…",
  "topics.reset.done": "Удалено торрентов: {count}. Поставлено в очередь на проверку.",
  "topics.reset.warnings": "Некоторые торренты удалить не удалось:",
  "topics.reset.close": "Закрыть",

  // Режим «только уведомления» (issue #184) — тема отслеживается и
  // анонсируется, но никогда не отправляется торрент-клиенту.
  "topics.notifyOnly.badge": "Только уведомления",
  "topics.notifyOnly.label": "Только уведомления — не скачивать",
  "topics.notifyOnly.help":
    "Продолжать проверять эту тему и присылать уведомление о новом выпуске, ничего не отправляя торрент-клиенту. Клиент для загрузки не нужен.",
  "topics.notifyOnly.announceCurrent":
    "Сообщить и о выпуске, который есть сейчас",
  "topics.notifyOnly.silentWarning":
    "У этой темы нет уведомителя, подписанного на новые выпуски, поэтому она будет проверяться молча и вы ничего о ней не узнаете. Выберите ниже уведомитель, который получает новые выпуски, или назначьте уведомитель по умолчанию на странице «Уведомления».",
  "topics.notifyOnly.toggleBackNotice":
    "Выпуски, замеченные, пока тема была в режиме «только уведомления», скачаны не будут — загрузится только следующее изменение. Если нужен текущий выпуск, используйте «Сбросить» для этой темы.",

  // Следовать за заголовком темы на трекере: шедулер держит имя темы в
  // актуальном состоянии при каждой проверке.
  "topics.followTitle.label": "Следовать за заголовком на трекере",
  "topics.followTitle.help":
    "Если трекер переименует тему, имя обновится автоматически. Выключается само, если вы введёте имя вручную. Зависит от трекера: некоторые отдают заголовок страницы вместо названия релиза.",
  "topics.followTitle.lockedHint":
    "Отключено, пока имя редактируется: сначала сохраните новое имя, затем включите снова.",

  // Интервал проверки темы (issue #204)
  "topics.interval.label": "Интервал проверки",
  "topics.interval.help":
    "Как часто Marauder проверяет, не вышел ли новый выпуск. Сериалу, который обновляется раз в неделю, не нужна проверка каждые несколько минут.",
  "topics.interval.badgeTitle": "Проверяется каждые {interval}",
  "topics.interval.seconds": "{n} с",
  "topics.interval.minutes": "{n} мин",
  "topics.interval.hours": "{n} ч",
  "topics.interval.days": "{n} дн.",

  // Политика замены предыдущей версии при обновлении (issue #101)
  "topics.replaceOnUpdate.label": "Заменять предыдущую версию при обновлении",
  "topics.replaceOnUpdate.help":
    "При обнаружении нового выпуска удалять из клиента ранее скачанный торрент вместо того, чтобы хранить все версии. Подходит для одиночных выпусков (фильмы, перевыпущенные сезоны) — не для сериалов по сериям.",
  "topics.replaceOnUpdate.deleteData": "Также удалить старые файлы с диска",
  "topics.updatePolicy.addPaused": "Добавлять обновления на паузе",
  "topics.updatePolicy.addPausedHelp":
    "При обновлении торрента добавлять новую версию в клиент на паузе, чтобы вы сами выбрали файлы. Первая загрузка начинается как обычно.",
  "topics.updatePolicy.onlyNewFiles": "Скачивать только новые файлы",
  "topics.updatePolicy.onlyNewFilesHelp":
    "При обновлении торрента пропускать файлы, которые были в предыдущей версии (то же имя и размер), и скачивать только добавленные. Если Marauder не может определить новые файлы, торрент добавляется на паузе.",
  "topics.updatePolicy.deleteDataLocked":
    "Удаление старых файлов выключено: при «Скачивать только новые файлы» старые файлы были бы потеряны.",
  "topics.updatePolicy.unsupported":
    "{client} не умеет ставить на паузу и выбирать файлы. Эти настройки работают с qBittorrent, Transmission и Deluge.",
  "topics.updatePolicy.deleteDataLockedFolder":
    "Удаление старых файлов выключено: с именем папки обе версии лежат в одной папке, и новые файлы тоже были бы удалены.",

  // Имя папки в клиенте (issue #225)
  "topics.sonarr.linked": "Связано с сериалом {series} в Sonarr",
  "topics.sonarr.cleanupPendingDelete":
    "Сериала {series} больше нет в Sonarr. Тема будет удалена после {date}.",
  "topics.sonarr.cleanupPendingPause":
    "Сериала {series} больше нет в Sonarr. Тема будет поставлена на паузу после {date}.",
  "topics.sonarr.cleanupPaused":
    "Marauder поставил тему на паузу: сериала {series} больше нет в Sonarr. Возобновите её, чтобы она работала дальше.",
  "topics.sonarr.cleanupKeep":
    "Чтобы этого не произошло, верните сериал в Sonarr, свяжите тему с другим сериалом или удалите связь.",
  "topics.sonarrTitle.label": "Давать торрентам имя, понятное Sonarr ({series})",
  "topics.sonarrTitle.help": "Сохраняется сразу. Действует со следующей загрузки.",
  "topics.sonarrTitle.unsupported": "{client} не умеет задавать имя торрента. Используйте qBittorrent или Deluge.",
  "topics.sonarrTitle.failed": "Не удалось сохранить настройку.",
  "topics.import.pending": "Ждём, пока Sonarr импортирует",
  "topics.import.imported": "Sonarr импортировал: {detail}",
  "topics.import.blocked": "Sonarr не импортировал {label}: {detail}",
  "topics.sonarrSeries.label": "Сериал в Sonarr",
  "topics.sonarrSeries.none": "Не связано",
  "topics.sonarrSeries.loadFailed": "Не удалось прочитать ваши сериалы Sonarr.",
  "topics.sonarrSeries.retry": "Повторить",
  "topics.sonarrSeries.filter": "Найти сериал",
  "topics.sonarrSeries.choose": "Выбрать сериал",
  "topics.sonarrSeries.change": "Изменить",
  "topics.sonarrSeries.remove": "Убрать связь",
  "topics.sonarrSeries.save": "Сохранить сериал",
  "topics.sonarrSeries.cancel": "Оставить как было",
  "topics.sonarrSeries.failed": "Не удалось сохранить сериал Sonarr.",
  "topics.sonarrSeries.unreachable": "{instance} не отвечает, поэтому его сериалов здесь нет.",
  "topics.sonarrSeries.categoryHint": "Sonarr импортирует только из своей категории, поэтому укажите для темы такую же.",
  "topics.sonarrRecheck.button": "Спросить Sonarr о последней загрузке",
  "topics.sonarrRecheck.started": "Marauder спросит Sonarr в течение минуты. Ответ появится под темой.",
  "topics.sonarrRecheck.nothing": "Нет завершённой загрузки, о которой можно спросить, или Sonarr её уже импортировал.",
  "topics.sonarrRecheck.failed": "Не удалось спросить Sonarr. Попробуйте ещё раз.",
  "topics.sonarrPreview.heading": "Предпросмотр имени",
  "topics.sonarrPreview.loading": "Спрашиваем Sonarr об имени…",
  "topics.sonarrPreview.failed": "Предпросмотра нет: Sonarr не ответил или в нём нет этого сериала.",
  "topics.sonarrPreview.basis": "Составлено по названию темы и файлам последней загрузки. При загрузке учитываются ещё текущее название на трекере и имя самого торрента, поэтому настоящее имя может отличаться.",
  "topics.sonarrPreview.topic": "Название темы",
  "topics.sonarrPreview.title": "Имя для Sonarr",
  "topics.sonarrPreview.unchanged": "Торрент сохранит своё имя",
  "topics.sonarrPreview.series": "Сериал",
  "topics.sonarrPreview.episodes": "Серии",
  "topics.sonarrPreview.unclear": "Неясно",
  "topics.sonarrPreview.formats": "Пользовательские форматы",
  "topics.sonarrPreview.noFormats": "Нет",
  "topics.sonarrPreview.lostFormats": "Эти пользовательские форматы Sonarr находит в названии темы, но не в новом имени:",
  "topics.sonarrPreview.mode": "Нумерация",
  "topics.sonarrPreview.mode.standard": "Обычная",
  "topics.sonarrPreview.mode.daily": "По датам",
  "topics.sonarrPreview.mode.anime": "Аниме",
  "topics.sonarrPreview.gaps": "Некоторых серий из этого диапазона нет в торренте. Sonarr может оставить предупреждение после импорта.",
  "topics.sonarrPreview.noFiles": "Файлы ещё неизвестны, поэтому имя составлено только по названию. Настоящее имя будет составлено по файлам при следующей загрузке.",
  "topics.sonarrPreview.result.unsupported_numbering": "Нумерация по датам и аниме пока не поддерживается.",
  "topics.sonarrPreview.result.no_episodes": "Сезоны и серии неясны.",
  "topics.sonarrPreview.result.mixed_quality": "В раздаче указано несколько качеств.",
  "topics.sonarrPreview.result.mismatch": "Sonarr не связывает новое имя с этим сериалом.",
  "topics.sonarrPreview.result.error": "Sonarr не смог проверить имя.",
  "topics.folderName.label": "Имя папки в клиенте",
  "topics.folderName.mode.default": "Как на трекере",
  "topics.folderName.mode.keep": "Сохранять имя из клиента",
  "topics.folderName.mode.custom": "Своё имя",
  "topics.folderName.help.default": "Папка торрента получает имя, которое даёт трекер.",
  "topics.folderName.help.keep":
    "Каждое обновление получает имя папки предыдущей версии в клиенте, поэтому переименованная там папка остаётся переименованной.",
  "topics.folderName.help.custom": "Папка торрента получает это имя при каждой загрузке и обновлении.",
  "topics.folderName.customLabel": "Своё имя папки",
  "topics.folderName.limits":
    "Обновления попадают в ту же папку и используют уже скачанные файлы. Magnet-ссылки и торренты из одного файла сохраняют имя с трекера.",
  "topics.folderName.unsupported":
    "{client} не умеет переименовывать папки. Эта настройка работает с qBittorrent, Transmission и Deluge.",

  // Notifier event subscriptions (which events a notifier fires on)
  "notifiers.events.prefix": "Уведомлять о",
  "notifiers.notify_on": "Уведомлять о",

  // Canonical event labels (notifier picker + topic timeline)
  "events.topic_added": "тема добавлена",
  "events.check_started": "проверка начата",
  "events.check_completed": "проверка завершена",
  "events.release_found": "новый релиз",
  "events.download_submitted": "отправлено клиенту",
  "events.download_progress": "прогресс загрузки",
  "events.download_completed": "загрузка завершена",
  "events.import_completed": "импортировано в Sonarr",
  "events.import_blocked": "не импортировано в Sonarr",
  "events.check_failed": "ошибка",
  "events.session_expired": "сессия истекла",
  "events.sonarr_cleanup": "сериал удалён из Sonarr",
  "events.series_missing": "сериала больше нет в Sonarr",
  "events.series_returned": "сериал снова в Sonarr",
  "events.topic_paused": "пауза: сериал удалён из Sonarr",
  "events.cleanup_held": "очистка Sonarr приостановлена",
  "events.topic_reset": "тема сброшена",

  // Topic history timeline
  "topics.history.empty": "История пока пуста",
  "topics.history.show": "История",
  "topics.history.hide": "Скрыть историю",
  "topics.history.repeated": "повторов: {count}",

  // Generic
  "common.loading": "Загрузка...",
  "common.justNow": "только что",
  "common.never": "никогда",

  // Changelog page and the "What's new" dialog
  "changelog.title": "Список изменений",
  "changelog.blurb": "Что изменилось в каждой версии, сначала новые. Описания на английском.",
  "changelog.whatsNew": "Что нового",
  "changelog.releases.one": "версий: {count}",
  "changelog.releases.other": "версий: {count}",
  "changelog.group.added": "Добавлено",
  "changelog.group.changed": "Изменено",
  "changelog.group.security": "Безопасность",
  "changelog.group.fixed": "Исправлено",
  "changelog.more": "и ещё {count}",
  "changelog.allChanges": "Все изменения",
  "changelog.gotIt": "Понятно",
  "changelog.close": "Закрыть",
  "changelog.noChanges": "Нет изменений для пользователей",
  "changelog.empty": "Записей пока нет",
  "changelog.loadError": "Не удалось загрузить список изменений.",
  "changelog.older": "Более ранние версии на GitHub",
};

export default ru;
