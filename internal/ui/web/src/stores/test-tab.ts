// testTab is a tab's document as a watch reads it, for tests: hidden or not, and show, which tells its listeners the
// tab shows again
export function testTab() {
  const handlers = new Set<() => void>();
  return {
    doc: {
      hidden: false,
      addEventListener: (_: string, h: () => void) => handlers.add(h),
      removeEventListener: (_: string, h: () => void) => handlers.delete(h),
    },
    show: () => {
      for (const h of handlers) h();
    },
  };
}
