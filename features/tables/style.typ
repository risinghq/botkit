// The type, colours and spacing that every picture shares. The values are those of
// the light theme of @risinghq/ui, which the website of the bot uses too.
#let ink = oklch(21%, 0, 0deg)
#let muted = oklch(48%, 0, 0deg)
#let subtle = oklch(54%, 0, 0deg)
#let rule = oklch(92.9%, 0, 0deg)
#let strong-rule = oklch(85.8%, 0, 0deg)
#let accent = oklch(52%, 0.19, 160deg)

// A chat shows a picture some 300 points wide, so the text is large for its page.
#let narrow = 330pt
#let margin = 22pt

#let small(value) = text(size: 11.5pt, fill: muted, value)

#let framed(body) = {
  set page(width: auto, height: auto, margin: margin, fill: white)
  set text(font: ("Inter", "Noto Color Emoji", "Noto Sans", "DejaVu Sans"), size: 13.5pt, fill: ink)
  set par(leading: 0.5em)
  body
}

// The narrowest block that needs no more lines than width does, so that no word is
// left alone on the last line. It needs a context.
#let balanced(width, body) = {
  let height-at(share) = measure(block(width: width * share, body)).height
  let shares = range(50, 101).map(percent => percent * 1%)

  block(width: width * shares.find(share => height-at(share) <= height-at(100%)), body)
}

#let titled(title, width, body, detail: "", note: "") = block(width: width, {
  set block(spacing: 0pt)
  balanced(width, par(leading: 0.55em, text(size: 19pt, weight: 600, tracking: -0.02em, title)))
  if detail != "" { block(above: 11pt, small(detail)) }
  block(above: 20pt, body)
  if note != "" { block(above: 16pt, text(size: 10.5pt, fill: subtle, note)) }
})
