import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { InputBlock } from '@/components/input-block';
import { testBoot } from '@/components/test-boot';

type Under = Pick<Parameters<typeof InputBlock>[0], 'hint' | 'said' | 'note'>;

// The block drawn with an input, and what the input was told it is described by
const draw = (under: Under, group = false) => {
  let told: string | undefined = 'not drawn';
  const html = renderToString(
    <InputBlock id="x" label="Name" group={group} {...under}>
      {(f) => {
        told = f.describedBy;
        return <input id={f.id} aria-labelledby={group ? f.labelledBy : undefined} />;
      }}
    </InputBlock>,
  );
  return { html, told };
};

// The ids drawn after the input's own, in their order
const under = (html: string) =>
  [...(html.split('<input')[1] ?? '').matchAll(/ id="([^"]+)"/g)].map((m) => m[1]).slice(1);

describe(InputBlock, () => {
  it('describes the control by what is drawn under it, in the order drawn', () => {
    expect.assertions(5);
    testBoot();
    expect(draw({}).told).toBeUndefined();
    expect(draw({ hint: 'h' }).told).toBe('x-hint');
    expect(draw({ said: '' }).told).toBe('x-said');
    expect(draw({ note: '' }).told).toBe('x-note');
    const all = draw({ hint: 'h', said: 'no', note: 'n' });
    expect([all.told, under(all.html)]).toStrictEqual(['x-said x-note x-hint', ['x-said', 'x-note', 'x-hint']]);
  });

  it('says a refusal and a note as they come, and draws none of what it is not given', () => {
    expect.assertions(3);
    testBoot();
    const { html } = draw({ said: 'no', note: 'n' });
    expect(html).toMatch(/<p id="x-said" aria-live="polite"[^>]*>no<\/p>/);
    expect(html).toMatch(/<p id="x-note" aria-live="polite"[^>]*>n<\/p>/);
    expect(draw({}).html).not.toMatch(/x-(said|note|hint)/);
  });

  it('labels one control by a label for it, and names a group by words of its own', () => {
    expect.assertions(3);
    testBoot();
    expect(draw({}).html).toMatch(
      /^<div data-testid="input-block"[^>]*><label id="x-head" for="x">Name<\/label><input id="x"/,
    );
    const group = draw({}, true).html;
    expect(group).toMatch(/<span id="x-head">Name<\/span><input id="x" aria-labelledby="x-head"/);
    expect(group).not.toContain('<label');
  });

  it('marks a block optional after its words, hides it whole and places it by its margins alone', () => {
    expect.assertions(2);
    testBoot();
    expect(
      renderToString(
        <InputBlock id="x" label="Name" optional>
          {(f) => <input id={f.id} />}
        </InputBlock>,
      ),
    ).toMatch(/<label id="x-head" for="x">Name<!-- --> <small class="[^"]*">ui_optional:undefined<\/small><\/label>/);
    expect(
      renderToString(
        <InputBlock id="x" label="Name" hidden place="mt-1.5">
          {(f) => <input id={f.id} />}
        </InputBlock>,
      ),
    ).toMatch(/^<div data-testid="input-block" class="grid gap-1.5 text-small font-semibold mt-1.5" hidden="">/);
  });
});
