#import "style.typ": framed, muted, narrow, rule, strong-rule, titled

#let data = json("table.json")
#let columns = calc.max(data.columns.len(), ..data.rows.map(row => row.len()))
#let headed = data.columns.len() > 0

// Only more columns than fit on a phone make the picture wider.
#let width = calc.max(narrow, columns * 110pt)
#let gutter = 16pt

// A number stays on the line of the word after it, and a long run with no space, such
// as a link, gets places to break.
#let breakable(value) = {
  let kept = value.replace(regex("\d (\p{L})"), run => run.text.replace(" ", "\u{a0}"))

  kept.replace(regex("\S{18,}"), run => run.text.clusters().join("\u{200b}"))
}

// A number with at most a short sign or unit beside it, such as "S/ 3.75" or "12 %".
#let is-number(value) = value.match(regex("^\D{0,4}\d[\d\s.,]*\D{0,3}$")) != none

#let is-section(row) = row.len() == 1 and columns > 1
#let full-rows = data.rows.filter(row => not is-section(row))
#let is-missing(value) = value.trim() in ("", "-", "–", "—", "?")
#let is-numeric(index) = {
  let known = full-rows.map(row => row.at(index)).filter(value => not is-missing(value))

  headed and index > 0 and known.len() > 0 and known.all(is-number)
}

// The names of things: one column, or two when all of them are short.
#let list() = {
  let names = data.rows.map(row => breakable(row.first()))
  let half = (width - gutter) / 2
  let is-short = names.all(name => measure(name).width <= half)
  let count = if names.len() > 5 and is-short { 2 } else { 1 }

  let side(names) = grid(
    columns: 1fr,
    inset: (y: 9pt),
    stroke: (_, y) => (top: 0.75pt + if y == 0 { strong-rule } else { rule }),
    ..names,
  )

  grid(
    columns: (1fr,) * count,
    column-gutter: gutter,
    ..names.chunks(calc.ceil(names.len() / count)).map(side),
  )
}

#let cell(index, value) = {
  let style = if is-numeric(index) { (number-width: "tabular") } else if index > 0 { (:) } else if headed { (weight: 500) } else { (fill: muted) }

  text(..style, breakable(value))
}

#let header(value) = text(size: 11.5pt, weight: 500, fill: muted, breakable(value))
#let section(value, above) = table.cell(colspan: columns, inset: (top: above), text(weight: 600, breakable(value)))

// What the columns do not need goes between them in equal parts, so the table always
// reaches both edges of the picture. A numeric column holds the space on its left.
#let widths() = {
  let last = columns - 1
  let natural = range(columns).map(index => {
    let cells = full-rows.map(row => measure(cell(index, row.at(index))).width)
    if headed { cells.push(measure(header(data.columns.at(index))).width) }

    calc.max(..cells) + if index < last { gutter } else { 0pt }
  })
  let spare = width - natural.sum()

  if spare < 0pt { (auto,) * columns } else {
    natural.enumerate().map(((index, size)) => {
      let holds-left = is-numeric(index)
      let holds-right = index < last and not is-numeric(index + 1)

      size + (int(holds-left) + int(holds-right)) * spare / last
    })
  }
}

#let grid-of-rows() = table(
  columns: widths(),
  align: (x, _) => if is-numeric(x) { right } else { left },
  stroke: none,
  inset: (x, _) => (left: 0pt, right: if x < columns - 1 { gutter } else { 0pt }, y: 9pt),
  ..data.columns.map(header),
  ..data.rows.enumerate().map(((index, row)) => {
    if is-section(row) { return (section(row.first(), if index == 0 { 9pt } else { 20pt }),) }

    let starts-group = index == 0 or is-section(data.rows.at(index - 1))
    let edge = if starts-group { strong-rule } else { rule }

    (table.hline(stroke: 0.75pt + edge), ..row.enumerate().map(((index, value)) => cell(index, value)))
  }).flatten(),
)

#show: framed
#context titled(data.title, width, note: breakable(data.note), if columns == 1 { list() } else { grid-of-rows() })
