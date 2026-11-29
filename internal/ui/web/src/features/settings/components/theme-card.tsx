import { SampleCard } from '@/components/sample-card';
import { t } from '@/lib/t';
import type { Card } from '@/features/settings/utils/settings-view';

interface ThemeCardProps {
  readonly card: Card;
  readonly checked: boolean;
  // disabled while the opening reads: a card kept is of the last read, a theme perhaps gone since
  readonly disabled: boolean;
  readonly onPick: () => void;
}

const PILL = 'rounded-full px-1.75 py-px text-label font-semibold';

// ThemeCard is a theme to choose: its sample (SampleCard), the card but its link the radio's label
export function ThemeCard({ card, checked, disabled, onPick }: ThemeCardProps) {
  return (
    <SampleCard
      testid="theme-card"
      of="themes"
      name={card.name}
      className="has-checked:outline-2 has-checked:outline-offset-1 has-checked:outline-ink has-checked:after:absolute has-checked:after:top-3.5 has-checked:after:right-3.5 has-checked:after:size-6.5 has-checked:after:rounded-full has-checked:after:bg-ink has-checked:after:[background-image:var(--tick)] has-checked:after:bg-size-[16px] has-checked:after:bg-center has-checked:after:bg-no-repeat has-checked:after:content-[''] has-[input:focus-visible:not(:checked)]:[outline:var(--ring)] has-[input:focus-visible:not(:checked)]:outline-offset-2 has-[label:hover]:bg-hover"
      pick={
        <input
          type="radio"
          name="theme"
          value={card.name}
          checked={checked}
          disabled={disabled}
          onChange={onPick}
          className="absolute opacity-0"
        />
      }
      title={
        <span data-testid="nm" className="flex flex-wrap items-center gap-1.5 text-body font-semibold">
          {card.name}
          {card.now ? <span className={`${PILL} bg-ink text-on-ink`}>{t('ui_theme_now')}</span> : null}
          {card.dir ? <span className={`${PILL} bg-sel text-muted`}>{t('ui_theme_own')}</span> : null}
        </span>
      }
      body={
        <>
          {card.about ? (
            <span data-testid="ds" className="text-label leading-[1.45] text-muted max-[600px]:hidden">
              {card.about}
            </span>
          ) : null}
          {card.dir ? <span className="font-mono text-label wrap-anywhere text-faint">{card.dir}</span> : null}
        </>
      }
    />
  );
}
