// i18n.go holds the UI-chrome translation catalog's own pure lookup
// logic -- no js/wasm build tag, the same "pure logic gets a plain
// native unit test" split spell.go/hunspell.go already establish. This
// is a distinct gap from every *document-content* language feature
// already built (spell checking, hyphenation, grammar checking, and
// task #106's own translate-selection backend all operate on the
// document a person is writing, in whatever language they chose for
// it): this file is about the *app's own chrome* -- toolbar tooltips,
// menu items, and so on -- being hardcoded English literals baked
// into index.html at build time (see cmd/genindex's own doc comment)
// with no way to swap them at all before this.
//
// UITranslations is keyed by the *exact* English string ui/*.gox
// already ships (not a separate invented key namespace): Tr looks a
// string up directly, so a translated string always corresponds to
// real, current English UI text, and an English string that later
// changes in ui/*.gox without its translation being updated simply
// stops matching -- falling back to the (now-current) English text
// automatically, rather than ever silently showing a stale
// translation next to text it no longer matches.
//
// Scope, deliberately not the entire app: this v1 slice covers
// editor/ui/toolbar.gox and editor/ui/filemenu.gox in full (the
// chrome a person looking at this app sees and touches constantly),
// plus editor/ui/settingspanel.gox's own panel heading and Save
// button -- not every field in that panel, most of which are
// operator/deployer-facing configuration (backend URLs, a telemetry
// payload description, 23 translate-target-language names) rather
// than everyday end-user chrome. Every other panel in editor/ui/
// (comments, tables, styles, snippets, forms, signatures, the
// keyboard shortcut reference, every Alert/Confirm dialog string
// scattered through editor/*.go) remains English-only -- see
// docs/ROADMAP.md's own i18n/l10n entry for the fuller reasoning and
// what's still open.
package model

// UILanguages is the UI-language picker's own option list (mirroring
// AvailableLanguages' own shape for the spell checker) -- "" (English)
// is always available with no lookup needed at all, since it's simply
// whatever text ui/*.gox already ships.
type uiLanguage struct {
	Code string
	Name string
}

var UILanguages = []uiLanguage{
	{"", "English"},
	{"es", "Español"},
}

// Tr returns s's own translation into locale, or ok=false when
// locale is "en"/"" (English -- never looked up, since it's simply
// whatever's already in the DOM) or when locale/s together have no
// entry in UITranslations, either because locale isn't a supported UI
// language or because s isn't one of the strings this pass translated.
// Callers (editor/i18n.go's applyUILanguage) treat ok=false as "use
// the original English text" -- the same degrade-to-English posture
// DictFor's own doc comment already establishes for spell-check
// languages.
func Tr(locale, s string) (string, bool) {
	if locale == "" || locale == "en" {
		return "", false
	}
	lang, ok := UITranslations[locale]
	if !ok {
		return "", false
	}
	translated, ok := lang[s]
	return translated, ok
}

// UITranslations holds every string this pass translates, by locale.
// Spanish is the only language covered so far -- see this file's own
// top doc comment for why (and what's still open).
var UITranslations = map[string]map[string]string{
	"es": {
		// --- toolbar.gox: Toolbar() ---
		"Undo (Ctrl/Cmd+Z)":                     "Deshacer (Ctrl/Cmd+Z)",
		"Redo (Ctrl/Cmd+Shift+Z or Ctrl/Cmd+Y)": "Rehacer (Ctrl/Cmd+Mayús+Z o Ctrl/Cmd+Y)",
		"Paragraph style":                       "Estilo de párrafo",
		"Normal":                                "Normal",
		"Title":                                 "Título",
		"Subtitle":                              "Subtítulo",
		"Heading 1":                             "Encabezado 1",
		"Heading 2":                             "Encabezado 2",
		"Heading 3":                             "Encabezado 3",
		"Heading 4":                             "Encabezado 4",
		"Heading 5":                             "Encabezado 5",
		"Heading 6":                             "Encabezado 6",
		"Edit or create named styles":           "Editar o crear estilos con nombre",
		"Font size":                             "Tamaño de fuente",
		"Size":                                  "Tamaño",
		"Font family":                           "Familia de fuente",
		"Search fonts...":                       "Buscar fuentes...",
		"Bold (Ctrl/Cmd+B)":                     "Negrita (Ctrl/Cmd+B)",
		"Italic (Ctrl/Cmd+I)":                   "Cursiva (Ctrl/Cmd+I)",
		"Underline (Ctrl/Cmd+U)":                "Subrayado (Ctrl/Cmd+U)",
		"Strikethrough":                         "Tachado",
		"Superscript (Ctrl/Cmd+.)":              "Superíndice (Ctrl/Cmd+.)",
		"Subscript (Ctrl/Cmd+,)":                "Subíndice (Ctrl/Cmd+,)",
		"Clear Formatting (Ctrl/Cmd+\\)":        "Borrar formato (Ctrl/Cmd+\\)",
		"Copy Formatting (Ctrl/Cmd+Alt+C): click a selection to copy its formatting, then drag-select new text to apply it": "Copiar formato (Ctrl/Cmd+Alt+C): haga clic en una selección para copiar su formato, luego seleccione texto nuevo para aplicarlo",
		"Insert or edit a link":  "Insertar o editar un enlace",
		"Text color":             "Color de texto",
		"Clear text color":       "Quitar color de texto",
		"Highlight color":        "Color de resaltado",
		"Clear highlight":        "Quitar resaltado",
		"Title Case":             "Mayúscula Inicial",
		"Sentence case":          "Mayúscula al inicio de la oración",
		"Bullet list":            "Lista con viñetas",
		"Numbered list":          "Lista numerada",
		"Line spacing":           "Interlineado",
		"Decrease left indent":   "Reducir sangría izquierda",
		"Increase left indent":   "Aumentar sangría izquierda",
		"Decrease right indent":  "Reducir sangría derecha",
		"Increase right indent":  "Aumentar sangría derecha",
		"Align left":             "Alinear a la izquierda",
		"Align center":           "Centrar",
		"Align right":            "Alinear a la derecha",
		"Justify":                "Justificar",
		"Space before paragraph": "Espacio antes del párrafo",
		"Space before":           "Espacio antes",
		"First-line indent (how far the paragraph's first line differs from the rest -- negative is a hanging indent)": "Sangría de primera línea (cuánto difiere la primera línea del resto del párrafo; negativo es una sangría francesa)",
		"First-line indent": "Sangría de primera línea",
		"Hanging -24":       "Francesa -24",
		"Columns:":          "Columnas:",
		"1 column":          "1 columna",
		"2 columns":         "2 columnas",
		"3 columns":         "3 columnas",
		"4 columns":         "4 columnas",
		"2 columns, wide then narrow (2:1 width ratio)":                   "2 columnas, ancha y luego angosta (proporción 2:1)",
		"2 columns, narrow then wide (1:2 width ratio)":                   "2 columnas, angosta y luego ancha (proporción 1:2)",
		"Space between columns":                                           "Espacio entre columnas",
		"Column gap":                                                      "Espacio entre columnas",
		"Design mode -- move and resize frames directly":                  "Modo de diseño: mover y redimensionar marcos directamente",
		"Explode the selected frame into 4 (Design mode only)":            "Dividir el marco seleccionado en 4 (solo en modo de diseño)",
		"Continuous scroll instead of paginated view":                     "Desplazamiento continuo en lugar de vista paginada",
		"Show a light guide line at each page's margin boundary":          "Mostrar una línea guía en el borde del margen de cada página",
		"Keyboard shortcut reference":                                     "Referencia de atajos de teclado",
		"Document outline -- jump to a heading":                           "Esquema del documento: ir a un encabezado",
		"Spelling & Grammar -- every flagged issue in this document":      "Ortografía y gramática: todos los problemas señalados en este documento",
		"Command history -- what changed and when":                        "Historial de comandos: qué cambió y cuándo",
		"Add a comment on the selected text":                              "Agregar un comentario al texto seleccionado",
		"Comments -- view, resolve, or delete":                            "Comentarios: ver, resolver o eliminar",
		"Tag this paragraph":                                              "Etiquetar este párrafo",
		"Decrease bullet nesting level (Shift+Tab)":                       "Reducir nivel de anidación de viñetas (Mayús+Tab)",
		"Increase bullet nesting level (Tab)":                             "Aumentar nivel de anidación de viñetas (Tab)",
		"Bullet list levels -- customize each nesting level's own symbol": "Niveles de lista con viñetas: personalizar el símbolo de cada nivel",
		"Insert a special character or symbol":                            "Insertar un carácter especial o símbolo",
		"Page size":                                                       "Tamaño de página",
		"Letter":                                                          "Carta",
		"A4":                                                              "A4",
		"Custom…":                                                         "Personalizado…",
		"Zoom":                                                            "Zoom",
		"Fit Width":                                                       "Ajustar ancho",
		"Fit Height":                                                      "Ajustar alto",
		"100%":                                                            "100%",
		"50%":                                                             "50%",
		"Insert image":                                                    "Insertar imagen",
		"Insert table":                                                    "Insertar tabla",
		"Insert a form field":                                             "Insertar un campo de formulario",
		"Insert formula (or type \"$$ \" at the start of a line)":                            "Insertar fórmula (o escriba \"$$ \" al inicio de una línea)",
		"Form fill mode -- click a form field to fill it in instead of editing the document": "Modo de llenado de formulario: haga clic en un campo para completarlo en lugar de editar el documento",
		"Background images -- fixed or random per page":                                      "Imágenes de fondo: fijas o aleatorias por página",
		"Page numbers, header & footer":                                                      "Números de página, encabezado y pie de página",
		"Page margins":                                                                       "Márgenes de página",
		"Image float (with the cursor on an image)":                                          "Flotación de imagen (con el cursor sobre una imagen)",
		"Float":                                "Flotar",
		"Left":                                 "Izquierda",
		"Right":                                "Derecha",
		"Center":                               "Centro",
		"Text wrap shape for a floating image": "Forma de ajuste de texto para una imagen flotante",
		"Wrap: Box":                            "Ajuste: Caja",
		"Wrap: Contour":                        "Ajuste: Contorno",
		"Edit mode (click to switch to View/read-only mode)":                         "Modo de edición (clic para cambiar a modo de solo lectura)",
		"Read the document (or selection) aloud -- needs a configured Voice backend": "Leer el documento (o la selección) en voz alta: requiere un backend de voz configurado",
		"Dictate -- speech to text (needs a configured Voice backend)":               "Dictar: voz a texto (requiere un backend de voz configurado)",
		"Find & Replace (Ctrl+F)":                     "Buscar y reemplazar (Ctrl+F)",
		"Theme, autosave interval, default page size": "Tema, intervalo de autoguardado, tamaño de página predeterminado",
		"Load a sandboxed JS plugin -- runs in an isolated Worker with no DOM/window access, only the exposed OnDesign.* API": "Cargar un plugin JS aislado: se ejecuta en un Worker aislado sin acceso al DOM/window, solo la API OnDesign.* expuesta",
		"Saved": "Guardado",
		"Autosaves to this browser's local storage a short pause after your last edit":                     "Se autoguarda en el almacenamiento local de este navegador poco después de su última edición",
		"Word/character/page count -- switches to the active selection's own counts whenever there is one": "Recuento de palabras/caracteres/páginas: cambia al recuento de la selección activa cuando hay una",

		// --- filemenu.gox: FileMenu() ---
		"File menu":                  "Menú de archivo",
		"Start a new blank document": "Comenzar un documento nuevo en blanco",
		"New Document":               "Documento nuevo",
		"Start a new document from a built-in template": "Comenzar un documento nuevo a partir de una plantilla incorporada",
		"New from Template…":                            "Nuevo desde plantilla…",
		"Insert a built-in snippet (dictionary, bibliography, reference, or quote entry) at the cursor": "Insertar un fragmento incorporado (diccionario, bibliografía, referencia o cita) en el cursor",
		"Insert Snippet…": "Insertar fragmento…",
		"Start a new document from a .docx file (Word 365, or a Google Doc downloaded as Word)": "Comenzar un documento nuevo a partir de un archivo .docx (Word 365, o un Google Doc descargado como Word)",
		"Import Word Document…":                            "Importar documento de Word…",
		"Browse, open, or duplicate saved documents":       "Explorar, abrir o duplicar documentos guardados",
		"Open Documents…":                                  "Abrir documentos…",
		"Save and restore versions of this document":       "Guardar y restaurar versiones de este documento",
		"Version History…":                                 "Historial de versiones…",
		"Sign this document, or check existing signatures": "Firmar este documento, o verificar firmas existentes",
		"Signatures…":                                      "Firmas…",
		"Insert a table of contents generated from this document's own headings": "Insertar una tabla de contenido generada a partir de los encabezados de este documento",
		"Insert Table of Contents": "Insertar tabla de contenido",
		"Insert a back-of-book index from every term marked so far (canvas context menu's own Mark for Index…)": "Insertar un índice a partir de todos los términos marcados hasta ahora (menú contextual del lienzo, «Marcar para índice…»)",
		"Insert Index": "Insertar índice",
		"Open this document as a PDF in a new tab, ready to print": "Abrir este documento como PDF en una pestaña nueva, listo para imprimir",
		"Print…":                         "Imprimir…",
		"Duplicate the current document": "Duplicar el documento actual",
		"Duplicate":                      "Duplicar",
		"Share this document by link":    "Compartir este documento por enlace",
		"Share…":                         "Compartir…",
		"Spell check language and downloadable dictionaries": "Idioma de corrección ortográfica y diccionarios descargables",
		"Language…": "Idioma…",
		"Sign in, or manage your signed-in account": "Iniciar sesión, o administrar su cuenta",
		"Account…":                    "Cuenta…",
		"Export the current document": "Exportar el documento actual",
		"Export ▸":                    "Exportar ▸",
		"Export as Markdown (.md)":    "Exportar como Markdown (.md)",
		"Markdown (.md)":              "Markdown (.md)",
		"Export as Text (.txt)":       "Exportar como texto (.txt)",
		"Text (.txt)":                 "Texto (.txt)",
		"Export as HTML (.html)":      "Exportar como HTML (.html)",
		"HTML (.html)":                "HTML (.html)",
		"Export as RTF (.rtf)":        "Exportar como RTF (.rtf)",
		"RTF (.rtf)":                  "RTF (.rtf)",
		"Export as EPUB (.epub)":      "Exportar como EPUB (.epub)",
		"EPUB (.epub)":                "EPUB (.epub)",
		"Export as PDF (.pdf)":        "Exportar como PDF (.pdf)",
		"PDF (.pdf)":                  "PDF (.pdf)",
		"Export as Word (.docx)":      "Exportar como Word (.docx)",
		"Word (.docx)":                "Word (.docx)",
		"Export as Braille (.brf)":    "Exportar como Braille (.brf)",
		"Braille (.brf)":              "Braille (.brf)",

		// --- settingspanel.gox: SettingsPanel() (panel heading + Save
		// only -- see this file's own top doc comment for why the rest
		// of this panel isn't covered by this pass) ---
		"Settings": "Configuración",
		"Save":     "Guardar",
	},
}
