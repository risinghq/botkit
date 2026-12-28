#let data = json("table.json")
#let ink = rgb("#1c2024")
#let muted = rgb("#60646c")
#let rule = rgb("#e3e5e8")
#let shade = rgb("#eef1f6")

#set page(width: auto, height: auto, margin: 16pt, fill: white)
#set text(font: ("Noto Sans", "DejaVu Sans", "Noto Color Emoji"), size: 12pt, fill: ink)
#set par(leading: 0.55em)

#let columns = calc.max(data.columns.len(), ..data.rows.map(row => row.len()))
#let headed = data.columns.len() > 0

// A phone shows a picture about 400 points wide at the size of its own text. Only
// more columns than fit there make the picture wider.
#let widest = calc.max(400pt, columns * 110pt)

// A long run with no space, such as a link, gets places to break.
#let breakable(value) = value.replace(regex("\S{18,}"), run => run.text.clusters().join("\u{200b}"))

#let heading(value) = text(size: 10.5pt, weight: "bold", fill: muted, breakable(value))
#let section(value) = table.cell(colspan: columns, fill: shade, text(weight: "bold", breakable(value)))
#let line(row) = row.enumerate().map(((index, value)) => {
  if not headed and index == 0 and columns > 1 { text(fill: muted, breakable(value)) } else { breakable(value) }
})

#context {
  let grid = table(
    columns: columns,
    align: left,
    stroke: (_, y) => if y > 0 { (top: 0.6pt + rule) },
    inset: (x: 8pt, y: 8pt),
    ..data.columns.map(heading),
    ..data.rows.map(row => if row.len() == 1 and columns > 1 { (section(row.first()),) } else { line(row) }).flatten(),
  )
  let width = calc.min(calc.max(measure(grid).width, 220pt), widest)

  set block(spacing: 10pt)
  block(width: width, inset: (x: 8pt), text(size: 16pt, weight: "bold", data.title))
  block(width: width, grid)
  if data.note != "" { block(width: width, inset: (x: 8pt), text(size: 10pt, fill: muted, breakable(data.note))) }
}
