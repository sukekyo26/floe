// KitEntry is a template, part or theme as the server lists it: about in the reader's language for a built-in one
export interface KitEntry {
  name: string;
  about: string;
  // dir is where one's own is, '' for a built-in one
  dir: string;
  // sample, of a part, says it has an example the server draws
  sample?: boolean;
}

// A mistake that stops every drawing: one's own parts, themes or templates
export interface Mistake {
  file?: string;
  line?: number;
  column?: number;
  text: string;
}

// Samples is what the server's samples are drawn of: the drawing read, and the theme of new pages a template's or part's
// is drawn in. The cards are drawn anew, their samples asked again, only when it changes
export interface Samples {
  drawing: string;
  theme: string;
}
