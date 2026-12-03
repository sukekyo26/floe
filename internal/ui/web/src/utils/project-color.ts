// PROJECT_COLORS is how many --color-pc* index.css has
export const PROJECT_COLORS = 10;

// projectColor is one of the PROJECT_COLORS colours, by the project's place in projectOrder; the faint one for none,
// and for one no entry has any more (picked, its last entry gone)
// LIMIT: from the eleventh project on the colours repeat; let the viewer pick them if projects come to be that many
export const projectColor = (name: string, ranks: ReadonlyMap<string, number>): string => {
  const rank = ranks.get(name);
  return rank === undefined ? 'var(--color-faint)' : `var(--color-pc${rank % PROJECT_COLORS})`;
};
