// Minimal i18n: French and English only. The language follows the browser; French is the default.

const fr = {
  'app.name.a': 'Book ', 'app.name.b': 'tracker',
  'title.suffix': 'Book tracker',

  'nav.main': 'Navigation principale', 'nav.library': 'Menu', 'nav.myReads': 'Mes lectures',
  'nav.add': 'Ajouter un livre', 'nav.catalog': 'Bibliothèque', 'nav.readers': 'Lecteurs', 'nav.admin': 'Administration',
  'admin.title': 'Administration', 'admin.intro': 'Réservé aux administrateurs.', 'admin.manageReads': 'Lectures',
  'admin.private': 'Privé',
  'settings.privacy': 'Confidentialité', 'settings.shareLabel': 'Partager mes lectures avec les autres lecteurs',
  'settings.shareHelp': 'Désactivé : les autres lecteurs ne voient plus ta page de lectures, tes statistiques ni ton nom dans la liste des lecteurs. Les administrateurs gardent l’accès à tes lectures pour pouvoir les gérer.',
  'api.reads_private': 'Ce lecteur garde ses lectures privées.',
  'api.rate_limited': 'Trop de requêtes : attends un instant puis réessaie.',
  'api.admin_reauth': 'Ta session est ancienne : déconnecte-toi puis reconnecte-toi pour utiliser l’administration.',
  'reads.adminNote': 'Mode administrateur : tu modifies les lectures de {name}. Les changements sont visibles par {name} et dans ses statistiques.',
  'admin.users': 'Utilisateurs', 'admin.books': 'Livres du catalogue',
  'admin.backup': 'Sauvegarde', 'admin.backupIntro': 'Télécharge une copie complète de la base de données (fichier SQLite). Elle ne contient ni les sessions ouvertes ni les images de couverture. Garde-la en lieu sûr : elle contient les adresses e-mail et toutes les lectures, y compris celles des lecteurs privés.', 'admin.backupButton': 'Télécharger la base de données', 'admin.backupDone': '{name} téléchargé.', 'admin.badge': 'Admin',
  'admin.reads.one': '{n} lecture', 'admin.reads.other': '{n} lectures', 'admin.addedBy': 'ajouté par {name}',
  'admin.searchBooks': 'Rechercher un livre', 'admin.done': 'C’est fait.',
  'admin.deleteUser': 'Supprimer l’utilisateur',
  'admin.deleteUserBody': 'Supprimer {name} et ses {n} lectures ? Les livres qu’il a ajoutés restent dans le catalogue. S’il se reconnecte avec pocket-id, un nouveau compte vide sera créé. Cette action est définitive.',
  'admin.deleteBook': 'Supprimer le livre', 'admin.deleteBookBody': 'Supprimer « {title} » du catalogue ? Cette action est définitive.',
  'admin.inUseHint': 'Ce livre a des lectures : fusionne-le avec un autre livre à la place.',
  'admin.mergeSelected': 'Fusionner les 2 livres sélectionnés', 'admin.select': 'Sélectionner « {title} »',
  'admin.selectHint': 'Coche deux livres pour les fusionner (un doublon et le livre à conserver).',
  'admin.selectedList': 'Sélection : {titles}',
  'admin.mergeTitle': 'Fusionner deux livres', 'admin.mergeChoose': 'Choisis le livre à conserver : l’autre sera supprimé et ses lectures passeront sur celui-ci.', 'admin.mergeKeep': 'Livre à conserver',
  'admin.mergeBody': 'Les lectures de « {from} » passent sur « {to} », puis « {from} » est supprimé. Cette action est définitive.',
  'admin.mergeConfirm': 'Fusionner',
  'api.forbidden': 'Réservé aux administrateurs.', 'api.book_in_use': 'Ce livre a des lectures : fusionne-le avec un autre livre.',
  'api.cannot_delete_self': 'Tu ne peux pas supprimer ton propre compte.', 'api.same_book': 'Choisis un autre livre.',
   'nav.stats': 'Statistiques', 'nav.settings': 'Réglages', 'nav.openMenu': 'Ouvrir le menu',
  'nav.signOut': 'Se déconnecter', 'theme.toLight': 'Passer en thème clair', 'theme.toDark': 'Passer en thème sombre',

  'login.title': 'Connexion',
  'login.intro': 'Note les livres que tu lis, suis ton rythme et compare-toi aux autres lecteurs.',
  'login.devUser': 'Utilisateur de développement',
  'login.devHelp': 'Pour les tests en local. N’importe quel nom fonctionne et crée l’utilisateur.',
  'footer.changelog': 'Voir le journal des modifications (version {version})',
  'changelog.title': 'Nouveautés', 'changelog.note': 'Ces notes sont rédigées en anglais.',
  'changelog.unreleased': 'Non publié', 'changelog.error': 'Impossible de charger le journal des modifications.',
  'login.oidc': 'Se connecter avec pocket-id',
  'login.err.failed': 'La connexion a échoué. Réessaie.', 'login.err.denied': 'La connexion a été refusée.',
  'login.err.expired': 'La tentative de connexion a expiré. Réessaie.', 'login.err.unavailable': 'Le service d’identité est injoignable pour le moment. Réessaie dans un instant.',
  'login.submit': 'Se connecter', 'login.notConfigured': 'La connexion n’est pas encore configurée.',

  'common.cancel': 'Annuler', 'common.dismiss': 'Fermer', 'common.finished': 'Terminé', 'common.reading': 'En cours',
  'common.unknownAuthor': 'Auteur inconnu', 'common.dismissToast': 'Fermer la notification',

  'unit.day.one': '{n} jour', 'unit.day.other': '{n} jours', 'unit.pagesPerDay': '{n} pages/jour', 'unit.pages': '{n} pages',

  'reads.title': 'Mes lectures', 'reads.titleOf': 'Lectures de {name}',
  'reads.adminAdd': 'Ajouter une lecture', 'picker.title': 'Ajouter une lecture pour {name}', 'picker.search': 'Chercher un livre du catalogue', 'picker.choose': 'Choisir',
  'reads.finishedTile': 'Terminés', 'reads.readingTile': 'En cours',
  'reads.sectionReading': 'En cours de lecture', 'reads.sectionFinished': 'Terminés',
  'reads.emptyTitle': 'Aucun livre enregistré', 'reads.emptyText': 'Ajoute le premier livre que tu as lu ou que tu lis.',
  'reads.rangeDone': '{from} au {to}', 'reads.startedOn': 'Commencé le {from}',
  'reads.finishToday': 'Terminer aujourd’hui', 'reads.editDates': 'Modifier les dates', 'reads.delete': 'Supprimer',
  'reads.markedFinished': 'Lecture marquée comme terminée.',

  'readDialog.addTitle': 'Ajouter cette lecture', 'readDialog.editTitle': 'Modifier les dates',
  'readDialog.startedOn': 'Commencé le', 'readDialog.finishedOn': 'Terminé le',
  'readDialog.finishedHelp': 'Laisse vide tant que tu lis encore.',
  'readDialog.hint': 'Un jour ou deux d’écart n’est pas grave. Tu pourras modifier les dates plus tard.',
  'readDialog.add': 'Ajouter cette lecture', 'readDialog.save': 'Enregistrer les dates',
  'readDialog.added': 'Lecture ajoutée.', 'readDialog.updated': 'Dates mises à jour.',

  'delete.title': 'Supprimer cette lecture ?',
  'delete.body': 'Ta lecture de « {title} » sera supprimée. Le livre reste dans le catalogue.',
  'delete.bodyAdmin': 'La lecture de « {title} » sera supprimée de façon définitive pour son lecteur. Le livre reste dans le catalogue.',
  'delete.confirm': 'Supprimer cette lecture', 'delete.done': 'Lecture supprimée.',

  'readers.title': 'Lecteurs', 'readers.intro': 'Les lecteurs qui partagent leurs lectures peuvent être consultés par les autres.',
  'readers.reader': 'Lecteur', 'readers.you': '(toi)', 'readers.notFound': 'Ce lecteur n’existe pas.',

  'add.title': 'Bibliothèque', 'add.search': 'Chercher dans le catalogue',
  'add.placeholder': 'Titre, auteur, série ou ISBN',
  'add.noMatch': 'Aucun livre ne correspond à ta recherche', 'add.catalogEmpty': 'Le catalogue est vide',
  'add.createOnce': 'Crée le livre une fois, et tous les lecteurs pourront le retrouver.',
  'add.createThis': 'Créer ce livre', 'add.notInCatalog': 'Pas dans le catalogue ?', 'add.createNew': 'Créer un nouveau livre',
  'add.addRead': 'Ajouter une lecture',

  'book.createTitle': 'Créer un livre', 'book.createEyebrow': 'Tout le monde pourra le retrouver dans le catalogue',
  'book.editTitle': 'Modifier le livre', 'book.editLink': 'Modifier le livre',
  'book.title': 'Titre', 'book.subtitle': 'Sous-titre', 'book.authors': 'Auteurs', 'book.authorsHelp': 'Un auteur par ligne.',
  'book.series': 'Série', 'book.seriesNumber': 'Numéro dans la série', 'book.seriesNumberHelp': 'Laisse vide s’il n’y a pas de série.',
  'book.isbn': 'ISBN', 'book.isbnHelp': 'ISBN-10 ou ISBN-13. Facultatif pour un livre ancien ou autoédité.',
  'book.language': 'Langue', 'book.publisher': 'Éditeur', 'book.publishedDate': 'Date de publication',
  'book.publishedPlaceholder': '2024 ou 2024-05-17', 'book.pages': 'Pages', 'book.description': 'Description',
  'book.create': 'Créer le livre', 'book.save': 'Enregistrer les modifications',
  'book.created': 'Livre créé.', 'book.updated': 'Livre mis à jour.',
  'book.details': 'Détails', 'book.seriesWithNumber': '{series}, n° {n}', 'book.published': 'Publication',
  'book.pagesWhole': 'Saisis le nombre de pages en nombre entier.',
  'lang.fr': 'Français', 'lang.en': 'Anglais', 'lang.es': 'Espagnol', 'lang.de': 'Allemand', 'lang.it': 'Italien',
  'lang.other': 'Autre / inconnue',

  'stats.title': 'Statistiques', 'stats.titleOf': 'Statistiques de {name}', 'stats.backToReads': 'Lectures de {name}',
  'stats.period': 'Période', 'stats.allTime': 'Depuis toujours',
  'stats.booksFinished': 'Livres terminés', 'stats.pagesRead': 'Pages lues', 'stats.pacePerDay': 'Rythme', 'stats.avgDays': 'Durée moyenne',
  'stats.avgPages': 'Pages par livre', 'stats.unitPagesDay': 'pages/jour', 'stats.unitDays': 'jours',
  'stats.chartBooks': 'Livres terminés', 'stats.chartPages': 'Pages lues', 'stats.chartPace': 'Rythme de lecture par livre',
  'stats.chartLanguages': 'Langues', 'stats.chartAuthors': 'Auteurs les plus lus',
  'stats.perMonth': 'par mois en {year}', 'stats.perYear': 'par année',
  'stats.pagesNote': 'Chaque livre compte dans le mois où il est terminé. Les livres sans nombre de pages sont ignorés.',
  'stats.paceNote': 'Un point par livre terminé : pages divisées par jours de lecture. La ligne pointillée est la moyenne.',
  'stats.average': 'moyenne {n}', 'stats.book': 'Livre', 'stats.finishedOn': 'Terminé le', 'stats.viewTable': 'Voir sous forme de tableau',
  'stats.tipBooks.one': '{period} : {n} livre', 'stats.tipBooks.other': '{period} : {n} livres',
  'stats.tipPages': '{period} : {n} pages', 'stats.tipPace': '{title} : {pace} pages/jour ({pages} pages en {days} jours)',
  'stats.emptyTitle': 'Pas encore de statistiques', 'stats.emptyMine': 'Termine un livre pour voir tes statistiques.',
  'stats.emptyOther': 'Ce lecteur n’a terminé aucun livre sur cette période.',
  'cover.label': 'Couverture', 'cover.help': 'Image JPEG, PNG ou WebP. Elle est redimensionnée automatiquement.',
  'cover.choose': 'Choisir une image', 'cover.remove': 'Retirer la couverture', 'cover.removed': 'Couverture retirée.',
  'cover.none': 'Pas de couverture', 'cover.errImage': 'Cette image n’a pas pu être lue. Choisis un fichier JPEG, PNG ou WebP.',
  'cover.uploadFailed': 'Le livre est enregistré, mais la couverture n’a pas pu être envoyée : {reason}',
  'scan.button': 'Scanner un code-barres', 'scan.title': 'Scanner un code-barres',
  'scan.hint': 'Place le code-barres de la quatrième de couverture dans le cadre.',
  'scan.preview': 'Aperçu de la caméra', 'scan.starting': 'Démarrage de la caméra…', 'scan.searching': 'Recherche d’un code-barres…',
  'scan.errInsecure': 'La caméra n’est disponible que sur une page sécurisée (HTTPS). Saisis l’ISBN à la main.',
  'scan.errDenied': 'L’accès à la caméra est refusé. Autorise-le dans les réglages du navigateur, ou saisis l’ISBN à la main.',
  'scan.errNoCamera': 'Aucune caméra n’a été trouvée. Saisis l’ISBN à la main.',
  'scan.errGeneric': 'La caméra n’a pas pu démarrer. Saisis l’ISBN à la main.',
  'scan.found': 'Code-barres lu : {isbn}.',
  'lookup.button': 'Chercher', 'book.saving': 'Enregistrement du livre…', 'book.savingCover': 'Téléchargement de la couverture.',
  'lookup.busy': 'Recherche du livre…', 'lookup.busyDetail': 'Interrogation de la BnF, de Google Books et d’Open Library.', 'lookup.needIsbn': 'Saisis d’abord un ISBN.',
  'lookup.found': 'Données trouvées via {sources}. Vérifie-les avant d’enregistrer.',
  'lookup.foundCover': 'Une couverture sera ajoutée.',
  'lookup.existing': 'Ce livre est déjà dans le catalogue.', 'lookup.openExisting': 'Ouvrir la fiche',
  'lookup.source.bnf': 'BnF', 'lookup.source.google': 'Google Livres', 'lookup.source.openlibrary': 'Open Library',
  'add.lookupIsbn': 'Chercher cet ISBN en ligne',
  'settings.theme': 'Thème', 'settings.themeGroup': 'Thème de l’interface', 'settings.themeSystem': 'Système',
  'settings.themeLight': 'Clair', 'settings.themeDark': 'Sombre',
  'settings.themeHelp': 'Système suit le réglage clair ou sombre de ton appareil.',
  'settings.title': 'Réglages', 'settings.intro': 'Ces réglages sont enregistrés sur ton compte et suivent tes appareils.',
  'settings.language': 'Langue', 'settings.languageHelp': 'Remplace la langue du navigateur.',
  'settings.langAuto': 'Navigateur', 'settings.saved': 'Réglages enregistrés.', 'settings.group': 'Langue de l’interface',

  'err.network': 'Le serveur est injoignable. Vérifie ta connexion et réessaie.',
  'err.generic': 'Une erreur est survenue. Réessaie.',
  'err.notFound': 'Cette page n’existe pas.', 'err.loadFailed': 'Cette page n’a pas pu se charger',
  'err.serverDown': 'Le serveur ne répond pas', 'err.startFailed': 'L’application n’a pas pu démarrer.',
  'err.goHome': 'Aller à mes lectures',
  'api.invalid_json': 'La requête n’est pas valide.',
  'api.title_required': 'Le titre est obligatoire.',
  'api.text_too_long': 'Le titre ou la description est trop long.',
  'api.isbn_invalid': 'Cet ISBN n’est pas valide. Vérifie les chiffres et réessaie.',
  'api.published_date_invalid': 'La date de publication doit ressembler à 2024, 2024-05 ou 2024-05-17.',
  'api.pages_invalid': 'Le nombre de pages doit être compris entre 1 et 20000.',
  'api.series_number_invalid': 'Le numéro dans la série ne peut pas être négatif.',
  'api.too_many_authors': 'Il y a trop d’auteurs.',
  'api.invalid_user': 'Lecteur invalide.',
  'api.start_date_invalid': 'Saisis la date de début sous la forme d’un jour valide.',
  'api.end_date_invalid': 'Saisis la date de fin sous la forme d’un jour valide, ou laisse-la vide si tu lis encore.',
  'api.end_before_start': 'La date de fin ne peut pas précéder la date de début.',
  'api.date_in_future': 'Les dates ne peuvent pas être dans le futur.',
  'api.isbn_not_found': 'Aucune source ne connaît cet ISBN. Tu peux remplir la fiche à la main.',
  'api.cover_invalid': 'La couverture doit être une image JPEG, PNG ou WebP.',
  'api.cover_too_large': 'L’image est trop lourde (5 Mo maximum).',
  'api.language_invalid': 'Cette langue n’est pas disponible.',
  'api.theme_invalid': 'Ce thème n’est pas disponible.',
  'api.not_found': 'Introuvable.',
  'api.duplicate_isbn': 'Un livre avec cet ISBN existe déjà dans le catalogue.',
  'api.internal': 'Une erreur est survenue sur le serveur.',
  'api.unauthenticated': 'Ta session a expiré. Reconnecte-toi.',
};

const en = {
  'app.name.a': 'Book ', 'app.name.b': 'tracker',
  'title.suffix': 'Book tracker',

  'nav.main': 'Main navigation', 'nav.library': 'Menu', 'nav.myReads': 'My reads',
  'nav.add': 'Add a book', 'nav.catalog': 'Library', 'nav.readers': 'Readers', 'nav.admin': 'Administration',
  'admin.title': 'Administration', 'admin.intro': 'Administrators only.', 'admin.manageReads': 'Reads',
  'admin.private': 'Private',
  'settings.privacy': 'Privacy', 'settings.shareLabel': 'Share my reads with other readers',
  'settings.shareHelp': 'Off: other readers no longer see your reads page, your statistics or your name in the readers list. Administrators can still access your reads so that they can manage them.',
  'api.reads_private': 'This reader keeps their reads private.',
  'api.rate_limited': 'Too many requests: wait a moment and try again.',
  'api.admin_reauth': 'Your session is old: sign out and sign in again to use administration.',
  'reads.adminNote': 'Administrator mode: you are editing {name}’s reads. Changes are visible to {name} and in their statistics.',
  'admin.users': 'Users', 'admin.books': 'Catalog books',
  'admin.backup': 'Backup', 'admin.backupIntro': 'Download a full copy of the database (a SQLite file). It holds neither open sessions nor cover images. Keep it somewhere safe: it contains e-mail addresses and every read, including those of private readers.', 'admin.backupButton': 'Download the database', 'admin.backupDone': '{name} downloaded.', 'admin.badge': 'Admin',
  'admin.reads.one': '{n} read', 'admin.reads.other': '{n} reads', 'admin.addedBy': 'added by {name}',
  'admin.searchBooks': 'Search for a book', 'admin.done': 'Done.',
  'admin.deleteUser': 'Delete user',
  'admin.deleteUserBody': 'Delete {name} and their {n} reads? Books they added stay in the catalog. If they sign in again with pocket-id, a new empty account is created. This cannot be undone.',
  'admin.deleteBook': 'Delete book', 'admin.deleteBookBody': 'Delete “{title}” from the catalog? This cannot be undone.',
  'admin.inUseHint': 'This book has reads: merge it into another book instead.',
  'admin.mergeSelected': 'Merge the 2 selected books', 'admin.select': 'Select “{title}”',
  'admin.selectHint': 'Tick two books to merge them (a duplicate and the book to keep).',
  'admin.selectedList': 'Selected: {titles}',
  'admin.mergeTitle': 'Merge two books', 'admin.mergeChoose': 'Choose the book to keep: the other one is deleted and its reads move onto it.', 'admin.mergeKeep': 'Book to keep',
  'admin.mergeBody': 'Reads of “{from}” move to “{to}”, then “{from}” is deleted. This cannot be undone.',
  'admin.mergeConfirm': 'Merge',
  'api.forbidden': 'Administrators only.', 'api.book_in_use': 'This book has reads: merge it into another book.',
  'api.cannot_delete_self': 'You cannot delete your own account.', 'api.same_book': 'Choose a different book.',
   'nav.stats': 'Statistics', 'nav.settings': 'Settings', 'nav.openMenu': 'Open the menu',
  'nav.signOut': 'Sign out', 'theme.toLight': 'Switch to light theme', 'theme.toDark': 'Switch to dark theme',

  'login.title': 'Sign in',
  'login.intro': 'Log the books you read, track your pace and compare with other readers.',
  'login.devUser': 'Development user',
  'login.devHelp': 'Local testing only. Any name works and creates the user.',
  'footer.changelog': 'Show the changelog (version {version})',
  'changelog.title': 'What’s new', 'changelog.note': 'These notes are written in English.',
  'changelog.unreleased': 'Unreleased', 'changelog.error': 'The changelog could not be loaded.',
  'login.oidc': 'Sign in with pocket-id',
  'login.err.failed': 'Sign-in failed. Please try again.', 'login.err.denied': 'Sign-in was denied.',
  'login.err.expired': 'The sign-in attempt expired. Please try again.', 'login.err.unavailable': 'The identity service is unreachable right now. Try again in a moment.',
  'login.submit': 'Sign in', 'login.notConfigured': 'Sign-in is not configured yet.',

  'common.cancel': 'Cancel', 'common.dismiss': 'Dismiss', 'common.finished': 'Finished', 'common.reading': 'Reading',
  'common.unknownAuthor': 'Unknown author', 'common.dismissToast': 'Dismiss',

  'unit.day.one': '{n} day', 'unit.day.other': '{n} days', 'unit.pagesPerDay': '{n} pages/day', 'unit.pages': '{n} pages',

  'reads.title': 'My reads', 'reads.titleOf': '{name}’s reads',
  'reads.adminAdd': 'Add a read', 'picker.title': 'Add a read for {name}', 'picker.search': 'Search the catalog', 'picker.choose': 'Choose',
  'reads.finishedTile': 'Finished', 'reads.readingTile': 'Reading now',
  'reads.sectionReading': 'Reading now', 'reads.sectionFinished': 'Finished',
  'reads.emptyTitle': 'No books logged yet', 'reads.emptyText': 'Add the first book you have read or are reading.',
  'reads.rangeDone': '{from} to {to}', 'reads.startedOn': 'Started {from}',
  'reads.finishToday': 'Finish today', 'reads.editDates': 'Edit dates', 'reads.delete': 'Delete',
  'reads.markedFinished': 'Marked as finished.',

  'readDialog.addTitle': 'Add this read', 'readDialog.editTitle': 'Edit the dates',
  'readDialog.startedOn': 'Started on', 'readDialog.finishedOn': 'Finished on',
  'readDialog.finishedHelp': 'Leave empty while you are still reading.',
  'readDialog.hint': 'A day or two off is fine. You can change the dates later.',
  'readDialog.add': 'Add this read', 'readDialog.save': 'Save dates',
  'readDialog.added': 'Read added.', 'readDialog.updated': 'Dates updated.',

  'delete.title': 'Delete this read?',
  'delete.body': 'Your reading of "{title}" will be removed. The book stays in the catalog.',
  'delete.bodyAdmin': 'This reading of "{title}" will be permanently removed for its reader. The book stays in the catalog.',
  'delete.confirm': 'Delete this read', 'delete.done': 'Read deleted.',

  'readers.title': 'Readers', 'readers.intro': 'Readers who share their reads can be viewed by the others.',
  'readers.reader': 'Reader', 'readers.you': '(you)', 'readers.notFound': 'This reader does not exist.',

  'add.title': 'Library', 'add.search': 'Search the catalog',
  'add.placeholder': 'Title, author, series or ISBN',
  'add.noMatch': 'No book matches your search', 'add.catalogEmpty': 'The catalog is empty',
  'add.createOnce': 'Create the book once, and every reader can then find it.',
  'add.createThis': 'Create this book', 'add.notInCatalog': 'Not in the catalog?', 'add.createNew': 'Create a new book',
  'add.addRead': 'Add a read',

  'book.createTitle': 'Create a book', 'book.createEyebrow': 'Everyone will be able to find it in the catalog',
  'book.editTitle': 'Edit the book', 'book.editLink': 'Edit the book',
  'book.title': 'Title', 'book.subtitle': 'Subtitle', 'book.authors': 'Authors', 'book.authorsHelp': 'One author per line.',
  'book.series': 'Series', 'book.seriesNumber': 'Number in the series', 'book.seriesNumberHelp': 'Leave empty if there is no series.',
  'book.isbn': 'ISBN', 'book.isbnHelp': 'ISBN-10 or ISBN-13. Optional for old or self-published books.',
  'book.language': 'Language', 'book.publisher': 'Publisher', 'book.publishedDate': 'Publication date',
  'book.publishedPlaceholder': '2024 or 2024-05-17', 'book.pages': 'Pages', 'book.description': 'Description',
  'book.create': 'Create the book', 'book.save': 'Save changes',
  'book.created': 'Book created.', 'book.updated': 'Book updated.',
  'book.details': 'Details', 'book.seriesWithNumber': '{series}, number {n}', 'book.published': 'Published',
  'book.pagesWhole': 'Enter the number of pages as a whole number.',
  'lang.fr': 'French', 'lang.en': 'English', 'lang.es': 'Spanish', 'lang.de': 'German', 'lang.it': 'Italian',
  'lang.other': 'Other / unknown',

  'stats.title': 'Statistics', 'stats.titleOf': '{name}’s statistics', 'stats.backToReads': '{name}’s reads',
  'stats.period': 'Period', 'stats.allTime': 'All time',
  'stats.booksFinished': 'Books finished', 'stats.pagesRead': 'Pages read', 'stats.pacePerDay': 'Pace', 'stats.avgDays': 'Average time',
  'stats.avgPages': 'Pages per book', 'stats.unitPagesDay': 'pages/day', 'stats.unitDays': 'days',
  'stats.chartBooks': 'Books finished', 'stats.chartPages': 'Pages read', 'stats.chartPace': 'Reading pace per book',
  'stats.chartLanguages': 'Languages', 'stats.chartAuthors': 'Most read authors',
  'stats.perMonth': 'by month in {year}', 'stats.perYear': 'by year',
  'stats.pagesNote': 'Each book counts in the month it is finished. Books without a page count are left out.',
  'stats.paceNote': 'One dot per finished book: pages divided by reading days. The dashed line is the average.',
  'stats.average': 'average {n}', 'stats.book': 'Book', 'stats.finishedOn': 'Finished on', 'stats.viewTable': 'View as a table',
  'stats.tipBooks.one': '{period}: {n} book', 'stats.tipBooks.other': '{period}: {n} books',
  'stats.tipPages': '{period}: {n} pages', 'stats.tipPace': '{title}: {pace} pages/day ({pages} pages in {days} days)',
  'stats.emptyTitle': 'No statistics yet', 'stats.emptyMine': 'Finish a book to see your statistics.',
  'stats.emptyOther': 'This reader has not finished any book in this period.',
  'cover.label': 'Cover', 'cover.help': 'JPEG, PNG or WebP image. It is resized automatically.',
  'cover.choose': 'Choose an image', 'cover.remove': 'Remove the cover', 'cover.removed': 'Cover removed.',
  'cover.none': 'No cover', 'cover.errImage': 'This image could not be read. Choose a JPEG, PNG or WebP file.',
  'cover.uploadFailed': 'The book is saved, but the cover could not be uploaded: {reason}',
  'scan.button': 'Scan a barcode', 'scan.title': 'Scan a barcode',
  'scan.hint': 'Put the barcode from the back cover inside the frame.',
  'scan.preview': 'Camera preview', 'scan.starting': 'Starting the camera…', 'scan.searching': 'Looking for a barcode…',
  'scan.errInsecure': 'The camera only works on a secure page (HTTPS). Type the ISBN by hand.',
  'scan.errDenied': 'Camera access is blocked. Allow it in the browser settings, or type the ISBN by hand.',
  'scan.errNoCamera': 'No camera was found. Type the ISBN by hand.',
  'scan.errGeneric': 'The camera could not start. Type the ISBN by hand.',
  'scan.found': 'Barcode read: {isbn}.',
  'lookup.button': 'Look up', 'book.saving': 'Saving the book…', 'book.savingCover': 'Fetching the cover.',
  'lookup.busy': 'Looking up the book…', 'lookup.busyDetail': 'Asking the BnF, Google Books and Open Library.', 'lookup.needIsbn': 'Enter an ISBN first.',
  'lookup.found': 'Data found via {sources}. Check it before saving.',
  'lookup.foundCover': 'A cover will be added.',
  'lookup.existing': 'This book is already in the catalog.', 'lookup.openExisting': 'Open the book sheet',
  'lookup.source.bnf': 'BnF', 'lookup.source.google': 'Google Books', 'lookup.source.openlibrary': 'Open Library',
  'add.lookupIsbn': 'Look up this ISBN online',
  'settings.theme': 'Theme', 'settings.themeGroup': 'Interface theme', 'settings.themeSystem': 'System',
  'settings.themeLight': 'Light', 'settings.themeDark': 'Dark',
  'settings.themeHelp': 'System follows the light or dark setting of your device.',
  'settings.title': 'Settings', 'settings.intro': 'These settings are saved to your account and follow you across devices.',
  'settings.language': 'Language', 'settings.languageHelp': 'Overrides the browser language.',
  'settings.langAuto': 'Browser', 'settings.saved': 'Settings saved.', 'settings.group': 'Interface language',

  'err.network': 'Cannot reach the server. Check your connection and try again.',
  'err.generic': 'Something went wrong. Try again.',
  'err.notFound': 'This page does not exist.', 'err.loadFailed': 'This page could not load',
  'err.serverDown': 'The server is not responding', 'err.startFailed': 'The app failed to start.',
  'err.goHome': 'Go to my reads',
  'api.invalid_json': 'The request is not valid.',
  'api.title_required': 'The title is required.',
  'api.text_too_long': 'The title or description is too long.',
  'api.isbn_invalid': 'This ISBN is not valid. Check the digits and try again.',
  'api.published_date_invalid': 'The publication date must look like 2024, 2024-05 or 2024-05-17.',
  'api.pages_invalid': 'The number of pages must be between 1 and 20000.',
  'api.series_number_invalid': 'The number in the series cannot be negative.',
  'api.too_many_authors': 'Too many authors.',
  'api.invalid_user': 'Invalid reader.',
  'api.start_date_invalid': 'Enter the start date as a valid day.',
  'api.end_date_invalid': 'Enter the end date as a valid day, or leave it empty if you are still reading.',
  'api.end_before_start': 'The end date cannot be before the start date.',
  'api.date_in_future': 'Dates cannot be in the future.',
  'api.isbn_not_found': 'No source knows this ISBN. You can fill in the sheet by hand.',
  'api.cover_invalid': 'The cover must be a JPEG, PNG or WebP image.',
  'api.cover_too_large': 'The image is too large (5 MB maximum).',
  'api.language_invalid': 'This language is not available.',
  'api.theme_invalid': 'This theme is not available.',
  'api.not_found': 'Not found.',
  'api.duplicate_isbn': 'A book with this ISBN already exists in the catalog.',
  'api.internal': 'Something went wrong on the server.',
  'api.unauthenticated': 'Your session has expired. Sign in again.',
};

export const DICTS = { fr, en };

// English only if the browser's first supported language is English; otherwise French.
export function detectLang(languages = navigator.languages || [navigator.language]) {
  for (const l of languages) {
    const base = String(l || '').toLowerCase().split('-')[0];
    if (base === 'fr' || base === 'en') return base;
  }
  return 'fr';
}

// Current language. `lang` and `locale` are live bindings, updated by setLanguage().
export let lang = detectLang(typeof navigator === 'undefined' ? [] : undefined);
export let locale = lang === 'fr' ? 'fr-FR' : 'en-GB';
let plural = new Intl.PluralRules(lang);

function apply(next) {
  lang = next;
  locale = next === 'fr' ? 'fr-FR' : 'en-GB';
  plural = new Intl.PluralRules(next);
  if (typeof document !== 'undefined') document.documentElement.setAttribute('lang', next);
}
apply(lang);

export const LANGUAGES = ['fr', 'en'];

/** Applies the user's override ('fr' | 'en'), or the browser language when it is empty. */
export function setLanguage(override) {
  apply(LANGUAGES.includes(override) ? override : detectLang(typeof navigator === 'undefined' ? [] : undefined));
}

// t('key') or t('key', { n: 3 }). With `n`, picks key.one / key.other when they exist.
export function t(key, params = {}) {
  const dict = DICTS[lang];
  let text;
  if (params.n !== undefined && dict[`${key}.${plural.select(params.n)}`]) text = dict[`${key}.${plural.select(params.n)}`];
  else text = dict[key] ?? fr[key] ?? key;
  return text.replace(/\{(\w+)\}/g, (_, k) => (params[k] !== undefined ? params[k] : `{${k}}`));
}

export function hasKey(key) { return key in DICTS[lang]; }

