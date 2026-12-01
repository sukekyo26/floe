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

// Drawing is what keeps one's own from being read, the server's usererr.Report: the mistakes, or floe's own failure
export interface Drawing {
  mistakes?: Mistake[];
  failure?: string;
}
