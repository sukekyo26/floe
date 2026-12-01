import { NoteBox } from '@/components/note-box';
import { t } from '@/lib/t';
import type { Drawing, Mistake } from '@/types/kit';
import type { MessageKey } from '@/types/messages.gen';

// toldAt is a mistake at its place as the CLI words it
export const toldAt = (m: Mistake): string =>
  (m.file ? `${[m.file, m.line, m.line && m.column].filter(Boolean).join(':')}: ` : '') + m.text;

// OwnMistakes is the box of what keeps one's own templates, parts and themes from being read, under title; floe's own
// failure is said so, not as one's mistake. No id: the help keeps a hidden copy in each section drawn
export function OwnMistakes({ drawing, title }: { readonly drawing: Drawing; readonly title: MessageKey }) {
  if (drawing.failure) {
    return (
      <NoteBox testid="own-mistakes" tone="mistake">
        {t('ui_own_read_failed', drawing.failure)}
      </NoteBox>
    );
  }
  return (
    <NoteBox testid="own-mistakes" tone="mistake" title={t(title)}>
      <span className="font-mono">{(drawing.mistakes ?? []).map(toldAt).join('\n')}</span>
    </NoteBox>
  );
}
