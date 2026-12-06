package browsertest_test

import "testing"

// TestRenderedDesign draws design's samples of colour and type, which put the values written into a style
// attribute: each tile is the colour written and each sample the size and weight written, so the page's CSP lets the
// attribute through and html/template keeps a value of the shapes the schema lets in (not ZgotmplZ).
func TestRenderedDesign(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	s.write(t, "screen.svg", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 64" width="36" height="64"/>`)
	data := s.write(t, "design.yaml", `template: design
lang: en
title: Samples
goal: 'The samples'
screens:
  - { name: 'A screen', phone: screen.svg }
colors:
  - { name: 'Long', value: '#1d6670' }
  - { name: 'Short', value: '#abc' }
  - { name: 'Clear', value: '#1d667080' }
type:
  - { name: 'Title', size: '24px', weight: 700 }
  - { name: 'Small', size: '12.5px' }
`)
	s.floe(t, "publish", data, "--slug", "design-samples")
	b.navigate("/a/design-samples/?raw")
	got := b.eval(`(() => [...document.querySelectorAll('.tile')].map((e) => getComputedStyle(e).backgroundColor)
  .concat([...document.querySelectorAll('.sample')].map((e) => getComputedStyle(e).fontSize + ' ' + getComputedStyle(e).fontWeight))
  .join(', '))()`)
	if want := "rgb(29, 102, 112), rgb(170, 187, 204), rgba(29, 102, 112, 0.5), 24px 700, 12.5px 400"; got != want {
		t.Errorf("design's samples: %s, want %s, the values written", got, want)
	}
}

// TestRenderedDesignScreens lays design's screens out at 1400 px: a screen's images zoom as an image part's do, and
// a state's image lies in the middle of its card, the keyboard on its frame or not. A row of states holds at most two
// once one has an image (its box, not an image in its words), and a lone state is as wide as the row. A phone's image
// beside a computer's does not move as the keyboard comes onto the computer's.
func TestRenderedDesignScreens(t *testing.T) { //nolint:paralleltest // the browser tests share one Chrome, one at a time
	s := newSite(t)
	b := s.b
	s.write(t, "wide.svg", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2000 500" width="2000" height="500"/>`)
	s.write(t, "phone.svg", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 360 780" width="360" height="780"/>`)
	data := s.write(t, "design.yaml", `template: design
lang: en
title: Screens
goal: 'The screens'
screens:
  - { name: 'Both', pc: wide.svg, phone: phone.svg }
  - name: 'Three'
    phone: phone.svg
    states:
      - { name: 'A', image: phone.svg }
      - { name: 'B', image: phone.svg }
      - { name: 'C', image: phone.svg }
  - name: 'Words'
    phone: phone.svg
    states:
      - { name: 'A' }
      - { name: 'B' }
      - { name: 'C' }
      - { name: 'D', text: 'An image in words ![dot](phone.svg)' }
  - name: 'One'
    phone: phone.svg
    states:
      - { name: 'A', image: wide.svg }
`)
	s.floe(t, "publish", data, "--slug", "design-screens")
	b.size(1400, 1000, false)
	defer b.unsize()
	b.navigate("/a/design-screens/?raw")
	b.until("the frames set up", `document.querySelectorAll('.floe-zoom[data-zoomable=on]').length === 9`)

	pc := `document.querySelector('img[alt="Both (computer)"]')`
	if got := b.eval(pc + `.closest('[data-floe-look=zoom]').querySelector('.floe-zoom-tools').hidden`); got != "false" {
		t.Errorf("the computer's image, drawn smaller than its size: its toolbar is hidden %s, want shown", got)
	}
	b.eval(pc + `.closest('[data-floe-look=zoom]').querySelector('[data-zoom=in]').click(), 1`)
	if got := b.eval(`new DOMMatrix(getComputedStyle(` + pc + `).transform).a > 1`); got != "true" {
		t.Error("the computer's image does not zoom in")
	}

	// Per screen: the columns of its states, the rows they lie in, whether the first card is the row's width, and each
	// card's image's centre off the card's
	states := `[...document.querySelectorAll('.states')].map((st) => {
  const cards = [...st.children];
  const rows = new Set(cards.map((c) => Math.round(c.getBoundingClientRect().top))).size;
  const off = cards.map((c) => {
    const img = c.querySelector(':scope > [data-floe-look=zoom] img');
    if (!img) return '-';
    const r = c.getBoundingClientRect(), i = img.getBoundingClientRect();
    return Math.abs(Math.round(i.left + i.width / 2 - (r.left + r.width / 2)));
  });
  const whole = cards[0].getBoundingClientRect().width >= 0.95 * st.clientWidth ? 'whole' : 'part';
  return getComputedStyle(st).gridTemplateColumns.split(' ').length + ' columns, ' + rows + ' rows, ' + whole + ', off ' + off.join(' ');
}).join('; ')`
	// Three images: two a row, each in its card's middle. Words: as many as fit in the columns states of no image had
	// before, the image in words aside. One: the row's width. auto-fit lays the lone card over both columns
	want := "2 columns, 2 rows, part, off 0 0 0; 5 columns, 1 rows, part, off - - - -; 2 columns, 1 rows, whole, off 0"
	if got := b.eval(states); got != want {
		t.Errorf("the states: %s, want %s", got, want)
	}
	b.eval(`document.querySelector('.states .floe-zoom').focus(), 1`)
	if got := b.eval(states); got != want {
		t.Errorf("the states, the keyboard on the first image: %s, want %s", got, want)
	}

	// A state's image stops the keyboard when drawn smaller: its name tells which it is
	alts := `[...document.querySelectorAll('.states .floe-zoom img')].map((i) => i.alt).join('|')`
	if got, want := b.eval(alts), "Three: A|Three: B|Three: C|One: A"; got != want {
		t.Errorf("the states' images are named %s, want %s", got, want)
	}

	phone := `Math.round(document.querySelector('img[alt="Both (phone)"]').getBoundingClientRect().top + scrollY)`
	top := b.eval(phone)
	b.eval(pc + `.parentElement.focus(), 1`)
	if got := b.eval(phone); got != top {
		t.Errorf("the phone's image beside the computer's: at %s px with the keyboard on the computer's, want %s", got, top)
	}
}
