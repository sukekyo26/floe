// sampleHref is the sample the server draws of a theme, a template or a part: what SampleShot shows, and a tab opens
// larger
export const sampleHref = (kind: 'themes' | 'templates' | 'parts', name: string): string =>
  `/api/${kind}/${encodeURIComponent(name)}/sample`;

// SampleShot is a sample page, drawn by the server in the sandbox and never used, shrunk to its box (useShrink)
export function SampleShot({ src, title }: { readonly src: string; readonly title: string }) {
  return (
    <span
      data-testid="sample-shot"
      className="relative aspect-[900/640] overflow-hidden rounded-small border border-line bg-subtle"
    >
      <iframe
        src={src}
        loading="lazy"
        tabIndex={-1}
        title={title}
        sandbox=""
        aria-hidden="true"
        className="pointer-events-none absolute top-0 left-0 h-[640px] w-[900px] origin-top-left scale-(--shrink,0.25) border-0"
      />
    </span>
  );
}
