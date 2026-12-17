# Convert

**Status:** Draft · **Prefix:** CONV

## Purpose

Move content between PDF and other formats, make scans searchable, and make files smaller.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ToPdf | inputs, page_size, orientation, margin | files, enum, enum, enum | yes | word processing, spreadsheet, presentation, HTML, images (JPG, PNG, TIFF, HEIC) |
| FromPdf | input, target, pages, dpi | file, enum, range, int | yes | target: word processing, spreadsheet, presentation, JPG, PNG, text, PDF/A |
| Ocr | input, languages, output | file, list, enum | yes | output: searchable PDF, text |
| Compress | input, level | file, enum | yes | low, recommended, strong |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CONV-1 | Office documents convert to PDF keeping layout, fonts (embedded) and links; spreadsheets put each sheet's print area on pages. | given a document with a link, when converted, then the link works in the PDF |
| CONV-2 | Images convert one per page, fitted to the page size or with the page sized to the image; several images become one PDF in order. | given 3 JPGs with page size "fit image", when converted, then 3 pages match the images' sizes |
| CONV-3 | PDF to word processing keeps paragraphs, headings, tables and images as editable content; scanned pages are recognised first. | given a PDF with a table, when converted, then the output has an editable table |
| CONV-4 | PDF to images renders chosen pages at a chosen dpi (72–600), one image per page. | given pages 1–2 at 150 dpi, when converted, then two images at 150 dpi are returned |
| CONV-5 | Text recognition adds an invisible text layer to scanned pages in the chosen languages, so text can be searched and copied; pages that already have text are left as they are. | given a scanned page with "Invoice", when recognised, then searching "Invoice" in the result finds it |
| CONV-6 | Compress downsamples images (recommended: 150 dpi, strong: 72 dpi), recompresses them and removes unused objects; the result shows old and new size, and if it isn't smaller the original is returned. | given a 10 MB file of photos, when compressed, then the result is smaller and both sizes show |
| CONV-7 | PDF/A conversion produces an archival file with embedded fonts and no encryption, and reports what had to change. | given a PDF with an unembedded font, when converted to PDF/A, then the font is embedded |

## Examples

- 3 JPGs fit image → 3 pages of image size
- PDF with table → editable table
- scanned "Invoice" → searchable
- 10 MB photos PDF compressed → smaller, sizes shown
