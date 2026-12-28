#import "style.typ": accent, framed, ink, narrow, rule, small, titled

#let data = json("chart.json")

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
  let parts = whole.rev().clusters().chunks(3).map(part => part.join()).join("\u{202f}").rev()

  if value < 0 and units > 0 { "−" }
  parts
  if decimals > 0 { "." + "0" * (decimals - rest.len()) + rest }
}

// Each name stands above its bar, so a long one takes nothing from the bars.
#let bars() = {
  let most = calc.max(..data.values)
  let amounts = data.values.map(value => text(weight: 600, number-width: "tabular", number(value)))
  let share(value) = if most > 0 { 100% * value / most } else { 0% }

  stack(
    spacing: 14pt,
    ..data.labels.zip(data.values, amounts).map(((label, value, amount)) => stack(
      spacing: 6pt,
      grid(columns: (1fr, auto), column-gutter: 12pt, align: bottom, label, amount),
      block(width: 100%, height: 8pt, radius: 4pt, fill: rule, clip: true, rect(width: share(value), height: 100%, radius: 4pt, fill: accent)),
    )),
  )
}

#let line() = {
  let (least, high) = (calc.min(..data.values), calc.max(..data.values))
  // A line that falls near zero is drawn from zero, where people expect the bottom
  // to be. One that moves little, such as an exchange rate, would then look flat.
  let low = if least > 0 and least <= high / 2 { 0 } else { least }
  let span = if high > low { high - low } else { 1 }
  let last = data.values.last()

  let named(value, ..style) = text(..style, if value == 0 { "0" } else { number(value) })
  let at-end = named(last, size: 15pt, weight: 600, fill: accent.mix((ink, 30%)))
  let on-scale(value) = small(named(value))
  let scale = calc.max(measure(at-end).width, ..(low, high).map(value => measure(on-scale(value)).width))

  let (across, up) = (narrow - scale - 12pt, 180pt)
  let at(index, value) = (
    across * index / (data.values.len() - 1),
    if high > low { up * (high - value) / span } else { up / 2 },
  )
  let points = data.values.enumerate().map(((index, value)) => at(index, value))
  let mark(value, label) = place(dx: across + 12pt, dy: at(0, value).last() - measure(label).height / 2, label)

  block(width: 100%, height: up, inset: 0pt, {
    for value in (low, high).dedup() {
      place(dy: at(0, value).last(), std.line(length: across, stroke: 0.75pt + rule))
    }

    // A filled area says how much there is, which is true only above zero.
    if low == 0 {
      place(curve(
        fill: accent.transparentize(90%),
        curve.move((0pt, up)),
        ..points.map(point => curve.line(point)),
        curve.line((across, up)),
        curve.close(),
      ))
    }

    place(curve(
      stroke: (paint: accent, thickness: 2.25pt, join: "round", cap: "round"),
      curve.move(points.first()),
      ..points.slice(1).map(point => curve.line(point)),
    ))

    let (x, y) = points.last()
    place(dx: x - 4.5pt, dy: y - 4.5pt, circle(radius: 4.5pt, fill: accent, stroke: 2pt + white))

    // The value where the line ends matters most, so the others give way to it.
    let is-apart(value) = calc.abs(at(0, value).last() - y) > 18pt
    for value in (low, high).dedup().filter(is-apart) { mark(value, on-scale(value)) }
    mark(last, at-end)
  })

  let has-middle = data.labels.len() > 2 and calc.rem(data.labels.len(), 2) == 1
  let middle = if has-middle { data.labels.at(calc.quo(data.labels.len(), 2)) }

  block(above: 10pt, width: across, grid(
    columns: (1fr, auto, 1fr),
    align: (left, center, right),
    small(data.labels.first()), small(middle), small(data.labels.last()),
  ))
}

#show: framed
#context titled(data.title, narrow, detail: data.measure, note: data.note, if data.kind == "line" { line() } else { bars() })
