#let data = json("chart.json")
#let ink = rgb("#1c2024")
#let muted = rgb("#60646c")
#let rule = rgb("#d9dce1")
#let accent = rgb("#2f6fde")

#let width = 400pt

#set page(width: width + 32pt, height: auto, margin: 16pt, fill: white)
#set text(font: ("Noto Sans", "DejaVu Sans", "Noto Color Emoji"), size: 12pt, fill: ink)
#set par(leading: 0.55em)
#set block(spacing: 10pt)

// Every number has as many decimals as the one that needs most: up to three, as in
// an exchange rate, and none next to thousands.
#let decimals = if calc.max(..data.values.map(calc.abs)) >= 1000 { 0 } else {
  calc.max(..data.values.map(value => range(4).find(digits => digits == 3 or calc.round(value, digits: digits) == value)))
}

// A narrow space parts the thousands, since a comma or a dot means something else
// in another country.
#let number(value) = {
  let units = calc.round(calc.abs(value) * calc.pow(10, decimals))
  let whole = str(calc.quo(int(units), calc.pow(10, decimals)))
  let rest = str(calc.rem(int(units), calc.pow(10, decimals)))
  let grouped = whole.rev().replace(regex("\d{3}(\d)"), run => run.text).clusters()
  let parts = grouped.chunks(3).map(part => part.join()).join("\u{202f}").rev()

  if value < 0 and units > 0 { "−" }
  parts
  if decimals > 0 { "." + "0" * (decimals - rest.len()) + rest }
}

#let bars() = {
  let most = calc.max(..data.values)
  let room = calc.max(..data.values.map(value => measure(number(value)).width)) + 8pt
  let names = calc.min(calc.max(..data.labels.map(label => measure(label).width)), 150pt)
  let longest = width - names - 10pt - room

  grid(
    columns: (names, 1fr),
    column-gutter: 10pt,
    row-gutter: 9pt,
    align: horizon,
    ..data.labels.zip(data.values).map(((label, value)) => (
      label,
      stack(
        dir: ltr,
        spacing: 6pt,
        rect(width: if most > 0 { longest * value / most } else { 0pt }, height: 16pt, fill: accent, radius: (right: 3pt)),
        align(horizon, box(height: 16pt, align(horizon, number(value)))),
      ),
    )).flatten(),
  )
}

#let line() = {
  let (least, high) = (calc.min(..data.values), calc.max(..data.values))
  // A line that falls near zero is drawn from zero, where people expect the bottom
  // to be. One that moves little, such as an exchange rate, would then look flat.
  let low = if least > 0 and least <= high / 2 { 0 } else { least }
  let span = if high > low { high - low } else { 1 }
  let last = data.values.last()
  let scale = calc.max(..(low, high, last).map(value => measure(number(value)).width)) + 8pt
  let (across, up) = (width - scale - 4pt, 190pt)
  let at(index, value) = (
    across * index / (data.values.len() - 1),
    if high > low { up * (high - value) / span } else { up / 2 },
  )
  let points = data.values.enumerate().map(((index, value)) => at(index, value))
  let mark(value, ..style) = {
    let label = text(..style, if value == 0 { "0" } else { number(value) })

    place(dx: across + 8pt, dy: at(0, value).last() - measure(label).height / 2, label)
  }

  block(width: width, height: up, inset: 0pt, {
    for value in (low, high).dedup() {
      place(dy: at(0, value).last(), std.line(length: across, stroke: 0.6pt + rule))
    }

    place(curve(
      stroke: (paint: accent, thickness: 2.2pt, join: "round", cap: "round"),
      curve.move(points.first()),
      ..points.slice(1).map(point => curve.line(point)),
    ))

    let (x, y) = points.last()
    place(dx: x - 4pt, dy: y - 4pt, circle(radius: 4pt, fill: accent, stroke: 1.5pt + white))

    // The value where the line ends matters most, so the others give way to it.
    let apart = value => calc.abs(at(0, value).last() - y) > 16pt
    for value in (low, high).dedup().filter(apart) { mark(value, size: 10.5pt, fill: muted) }
    mark(last, weight: "bold", fill: accent)
  })

  let middle = calc.quo(data.labels.len() - 1, 2)
  let label(value) = text(size: 10.5pt, fill: muted, value)
  let ends = (label(data.labels.first()), label(data.labels.last()))

  block(width: across, {
    ends.first()
    h(1fr)
    if data.labels.len() > 2 and calc.rem(data.labels.len(), 2) == 1 { label(data.labels.at(middle)) }
    h(1fr)
    ends.last()
  })
}

#context {
  text(size: 16pt, weight: "bold", data.title)
  block(above: 8pt, below: 14pt, text(size: 11pt, fill: muted, data.measure))
  if data.kind == "line" { line() } else { bars() }
  if data.note != "" { block(above: 14pt, text(size: 10pt, fill: muted, data.note)) }
}
