import type { ChangeEvent, ReactElement } from 'react';
import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { Checkbox, Radio } from '@/components/check';

type Box = ReactElement<{ onChange: (e: ChangeEvent<HTMLInputElement>) => void }>;

describe(Checkbox, () => {
  it('draws a check box named and found as asked, and tells whether it is checked', () => {
    expect.assertions(4);
    const html = renderToString(
      <Checkbox checked id="mode" testid="sel" label="Select A" place="mt-0.5" onChange={() => undefined} />,
    );
    expect(html).toMatch(/^<input type="checkbox" id="mode" data-testid="sel" aria-label="Select A" /);
    expect(html).toContain(' checked=""');
    expect(html).toMatch(/ mt-0\.5"/);
    const got: boolean[] = [];
    (Checkbox({ checked: false, onChange: (on) => got.push(on) }) as Box).props.onChange({
      currentTarget: { checked: true },
    } as ChangeEvent<HTMLInputElement>);
    expect(got).toStrictEqual([true]);
  });
});

describe(Radio, () => {
  it('draws a radio of its group, with its value', () => {
    expect.assertions(2);
    const html = renderToString(<Radio checked={false} name="theme" value="ink" onChange={() => undefined} />);
    expect(html).toMatch(/^<input type="radio" /);
    expect(html).toMatch(/ name="theme" value="ink"/);
  });
});
