package templates

import "embed"

//go:embed index.gohtml search_grid.gohtml search_pagination.gohtml head.gohtml nav.gohtml
//go:embed footer.gohtml digits.gohtml mediaaccessdenied.gohtml detail_text.gotmpl detail.gohtml detail_image.gohtml
//go:embed detail_video.gohtml detail_audio.gohtml zoom.gohtml detail_pdf_dflip.gohtml
//go:embed detail_verovio.gohtml detail_webrecorder.gohtml detail_epub_foliate.gohtml
//go:embed impressum.gohtml kontakt.gohtml
var FS embed.FS
