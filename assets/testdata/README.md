# Test data

`emoji-subset.ttf` is Noto Color Emoji (`fonts/notoemoji`, a module of its
own) cut down with fontTools' `pyftsubset` to the characters the emoji tests
draw, so the tests check color glyphs and joined sequences without the full
10 MB font. Regenerate it after adding emoji to a test:

    pyftsubset ../../fonts/notoemoji/NotoColorEmoji.ttf --layout-features='*' \
        --unicodes=U+0020-007E,<the characters the tests use> \
        --output-file=emoji-subset.ttf

License: SIL OFL, in `emoji-subset-OFL.txt`.

`cjk-vf-subset.otf` is the Korean face of Noto Sans CJK's variable font
(`NotoSansCJK-VF.otf.ttc`, version 2.004) cut down to the space and U+D55C. Its
weight axis runs from 100 to 900 and defaults to 100, Thin, which is what the
weight tests need:

    pyftsubset NotoSansCJK-VF.otf.ttc --font-number=1 --unicodes=U+0020,U+D55C \
        --layout-features='' --output-file=cjk-vf-subset.otf

License: SIL OFL, in `cjk-vf-subset-OFL.txt`.
