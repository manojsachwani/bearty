# Changelog

## 0.1.8

- `bearty notify on` tells you when a Bear update removes your themes, with one macOS notification per update. It's off unless you turn it on.
- `bearty check` says whether Bear still has everything bearty installed.
- A new demo in the README, showing the current themes.

## 0.1.7

- Two new built-in themes for writing: **First Draft**, a typed manuscript in Courier Prime with red ribbon marks, and **Novella**, a page from a printed novel in Crimson Pro with indented paragraphs. Both have dark versions.
- `t` now shows a theme's dark version while you browse saved themes, not only while you edit one.

## 0.1.6

- Two new built-in themes: **Moss**, pale green paper with forest ink and terracotta accents in Literata, and **Lamplight**, dark blue paper with cream ink and amber headings in EB Garamond.
- Automatic colors are now always readable: the selected sidebar row (it could be nearly invisible), note previews and dates, tags, sidebar icons, code and syntax highlighting, and dark versions. Colors you pick yourself are never changed.
- The contrast warning also checks note previews, dates, the selected note, sidebar icons, list markers, to-do ticks and tags.
- "All these things" has clearer to-do ticks, headings and selected sidebar row.
- Fixed Indie Flower: bearty used the wrong name for it, so Bear could miss the font and themes using it were installed again on every switch.
- Search matches in dark themes use a dark gold, so light text on them can be read.

Themes you already installed pick up the new automatic colors the next time you run `bearty use`.

## 0.1.5

- Bear's original themes are now kept in `~/.config/bearty/originals` instead of `~/Downloads`. bearty checks them against Bear's code signature, so it can no longer save one of its own themes as the original. Older backups in `~/Downloads` still work.
- Originals are saved again after a Bear update changes them, and Restore no longer replaces a newer original with an older one.
- Re-apply puts back every theme a Bear update removed, not just the last one installed. Themes installed with 0.1.4 or earlier are only tracked if they were the last one; switch to the others once with `bearty use` to add them.
- Switching themes no longer carries over the last theme's line width, paragraph spacing or indent. Anything a theme doesn't set goes back to your own setting.
- bearty asks for your password before it quits Bear, opens Bear again if an install fails, and only marks a theme as installed once it is.
- The built-in themes and the pumpkin ink are slightly deeper, so they pass bearty's own contrast check. Themes you saved keep their colors.
- If macOS blocks changes to Bear, bearty says which setting allows them.

## 0.1.4

- One-step install: bearty quits Bear, installs the theme, selects it for light and dark mode, and opens Bear again.
- Switch Bear to a saved theme, fonts included (`bearty use <theme>`). Bear ignores fonts inside themes and uses one set of Typography settings for every theme, so switching in Bear's own Themes pane can't change the font; bearty switches both.
- Dark mode: add an automatic dark version of any theme, or choose its dark paper and ink. It's installed into a second slot and used when your Mac is in dark mode.
- Re-apply after Bear updates: bearty notices when an update removed its theme or fonts and offers to put them back (`bearty reapply`).
- Capture any of Bear's themes, or import a `.theme` file, as an editable bearty theme that matches the original exactly.
- New settings: the six highlighters, code block colors, syntax highlighting and code font, tag pills, and heading sizes.
- Font weights: pick any weight or italic for Google fonts (including variable fonts) and Mac fonts, for text and headings.
- A fuller preview with a highlight, a tag and a line of code, contrast warnings, and `t` to switch between light and dark.
- Commands for scripting: `list`, `slots`, `install`, `export`, `capture`, `import`, `reapply`, `restore`.

## 0.1.3

- bearty now uses its own dark background while it runs, so options, help and descriptions stay readable on any terminal theme. Your terminal's colors come back when it exits.
- Clearer wording throughout, with US spelling and new step names: Start › Paper › Ink › Type › Layout › Colors › Save › Install.

## 0.1.2

First public release.

- Build custom themes for the Bear notes app in a terminal UI, with a live preview of the note, sidebar and note list.
- Color picker for every color: hue, saturation and lightness bars, a palette on the number keys, and hex entry or paste.
- Separate colors for text, links, list markers, to-do ticks, headings, rule lines, the sidebar and the note list. Anything left alone follows your paper and ink.
- Typefaces: handwriting fonts (Inkina, Google handwriting fonts, macOS fonts), any font on your Mac, or any Google font, plus a separate heading typeface.
- Typography: size, line height, line width, paragraph spacing and paragraph indent.
- Install into a Bear theme slot with a backup of the original. Downloaded fonts go into Bear, and bearty can set Bear's own Typography settings so the theme's font shows up.
- Restore Bear's original theme, your typography settings, and remove fonts bearty added.
- Saved themes in `~/.config/bearty/themes`, editable in the app or by hand.
- Built-in themes: E-Paper, Paper Pro and All these things.
- Animated splash screen and small spring animations (`--no-motion` turns them off).
- Keys: `?` about, `esc` back, `q` or `ctrl+c` quit.
