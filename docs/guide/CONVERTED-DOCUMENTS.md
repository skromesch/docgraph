# Office and other converted documents

Word, PowerPoint, OpenDocument, RTF, EPUB, HTML, reStructuredText and Org files are turned into Markdown by [pandoc](https://pandoc.org/installing.html) before they are indexed. The original is never modified.

## What is kept and what is lost

| Content | Result |
|---|---|
| heading styles | Markdown headings, and so separate sections |
| tables | Markdown tables |
| images | alternative text only; text inside a picture is not read |
| presentation slides | one section per slide, without the speaker notes |

Text that was only made bold and large by hand is not a heading. A document without real heading styles becomes one long section cut by size; `expand=neighbors` suits it best.

## Where the converted text is stored

Under `.docgraph/converted/`, with the path of the original plus `.md`. Line numbers in the results refer to this copy. A missing copy is made again when a tool needs it.

## Failures

One conversion may take 60 seconds. A file pandoc cannot read is reported, and its earlier version stays searchable. The running server tries it again only after the file changes.

PowerPoint needs a recent pandoc: `pandoc --list-input-formats` has to list `pptx`.

PDF files are not supported. Convert them to text or Markdown first.
