import { useCallback, useEffect, useEffectEvent, useRef, useState } from 'react';

import { Bar } from '@/app/bar';
import { frameUp } from '@/app/frame-up';
import { appKeys, frameRows, pressDiff, pressStar, pressUp } from '@/app/keys';
import { useScreenModals } from '@/app/modals';
import { BackLink } from '@/components/back-link';
import { barMenuId, focusOn, menuBack } from '@/components/focus-places';
import { AnswerButton } from '@/features/answers/components/answer-button';
import { AnswerPane } from '@/features/answers/components/answer-pane';
import { CommentButton } from '@/features/answers/components/comment-button';
import { usePaneShown } from '@/features/answers/hooks/use-pane-shown';
import { answers, takeOpen } from '@/features/answers/stores/answers';
import { createAskLink } from '@/features/answers/stores/ask-link';
import { backWords } from '@/components/back-words';
import { BarActions } from '@/components/page-actions';
import { TextLink } from '@/components/text-link';
import { getBoot } from '@/config/boot';
import { SearchBox } from '@/features/page-list/components/search-box';
import { frameMoves } from '@/features/page-tree/stores/frame-moves';
import { SideTree } from '@/features/page-tree/components/side-tree';
import { FrameHead } from '@/features/reader/components/frame-head';
import { FramePage, type FrameAsk } from '@/features/reader/components/frame-page';
import { NotFound } from '@/features/reader/components/not-found';
import { PageNote } from '@/features/reader/components/page-note';
import { TagLine } from '@/features/tags/components/tag-line';
import { DiffView } from '@/features/versions/components/diff-view';
import { VersionNote } from '@/features/versions/components/version-note';
import { VersionSelect } from '@/features/versions/components/version-select';
import { diff as diffs } from '@/features/versions/stores/diff';
import { useKeys } from '@/hooks/use-keys';
import { freeToOpen } from '@/lib/modals';
import { menus } from '@/stores/menus';
import { composing } from '@/utils/keys';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';
import { go, here } from '@/lib/url';
import { listQuery } from '@/stores/list-query';
import { openPage } from '@/stores/open-page';
import { order } from '@/stores/order';
import { pages } from '@/stores/pages';
import type { Page } from '@/types/page';
import { backOf, listHref, listSearchHref, pageHref, rawHref } from '@/utils/page-urls';

// FrameRoute is a page whole, /a/{slug}/: the bar of the page's own (its way back, name, version and actions), its
// tags, a folder's tree, the notes of its versions, and the page, its diff or the words of none found, with the modals
// every screen opens. Nothing of the page shows before the list is read once: drawn before, a page there would show as
// not found for a moment
export function FrameRoute() {
  const { framed, served } = getBoot();
  const at = openPage.frameAt() ?? { slug: framed, file: '', v: 0 };
  const diff = openPage.diff();
  const { entries, read } = useStore(pages.state);
  const a = entries.find((x) => x.slug === framed) ?? null;
  // A folder's page is there when the server served its frame (its directory's list may leave it out, cut at its bound);
  // ?file= of any other entry is no page
  const found = read && a !== null && !a.missing && (a.folder ? served : !at.file);
  const page = found ? a : null;
  // A page not found has the list's search in its bar, to look for it
  const seeking = read && !found;
  // The diff is opened once: the list is read every few seconds, and what is chosen and the place reached must stay
  const [diffOf, setDiffOf] = useState<Page | null>(null);
  if (diff && page && diffOf === null) setDiffOf(page);

  // Where the page goes back to, as the rows that opened it kept it, read anew for a page come back to from the
  // browser's memory; a press of the link that goes there keeps that the rows go on (order.comeBack)
  const [back, setBack] = useState(() => backOf(order.keptBack(), here().origin));
  useEffect(() => {
    const shown = (e: PageTransitionEvent) => {
      if (!e.persisted) return;
      setBack(backOf(order.keptBack(), here().origin));
      const now = openPage.frameAt();
      if (now) order.keepAt(now);
    };
    addEventListener('pageshow', shown);
    return () => {
      removeEventListener('pageshow', shown);
    };
  }, []);
  const up = frameUp(back, order);
  const words = backWords(back);

  const { openers, openFind, findToggle, openHelp, openSettings, modals } = useScreenModals('frame');
  const actions = () => document.getElementById('frame-actions');
  const keys = appKeys({
    rows: frameRows({
      move: (step) => {
        frameMoves.moveFrame(step);
      },
      diff: diff
        ? (step) => {
            diffs.step(step);
          }
        : null,
    }),
    find: openFind,
    search: seeking
      ? () => {
          focusOn(document.getElementById('q'));
        }
      : undefined,
    findToggle,
    help: () => {
      openHelp('keys');
    },
    star: () => {
      pressStar(actions());
    },
    diff: () => {
      pressDiff(actions());
    },
    up: () => {
      // The back link is always there, hidden where the header's link goes the same way: h presses it alone
      pressUp('back');
    },
  });
  useKeys(keys);
  const keyNames = new Set(Object.keys(keys));
  const onKey = (key: string) => {
    keys[key]?.();
  };

  // The pane answers the latest version of the page whole; the page is told its questions to answer (askMarks) once it
  // says it was served at that version, so that a page the iframe was moved to is told nothing (ui.md)
  const answerable = found && !diff && at.v === 0 && !at.file;
  useEffect(() => {
    void answers.load(found ? at.slug : '');
  }, [found, at.slug]);
  const [link] = useState(() => createAskLink(answers));
  const [asked, setAsked] = useState<{ id: string; n: number } | null>(null);
  const [pressed, setPressed] = useState(0);
  const [arrived] = useState(() => takeOpen(at.slug));
  // The reader chooses a place in the page to comment on while choosing, which a place chosen, Escape in the page or the
  // bar's button ends; draft is the place chosen, written on in the pane till sent or given up
  const [choosing, setChoosing] = useState(false);
  const [draft, setDraft] = useState<{ pointer: string; n: number } | null>(null);
  // Each place chosen is new to the pane, the one given up before too
  const chosen = useRef(0);
  const { narrow, show } = usePaneShown(answers);
  useEffect(() => {
    link.choose(choosing);
  }, [link, choosing]);
  useEffect(() => {
    link.pick(draft?.pointer ?? null);
  }, [link, draft]);
  // written: words are written on the draft, which Add a comment goes back to rather than choose another place; seen
  // counts the presses of Comments that open the pane at the comments
  const [written, setWritten] = useState(false);
  const [seen, setSeen] = useState(0);
  // heldBack counts the presses of Add a comment that went back to the comment begun, each read out
  const [heldBack, setHeldBack] = useState(0);
  // The focus goes back to the first of ids shown in the bar, or to the page's menu, which holds them under 40rem
  const focusBar = (...ids: string[]) => {
    const button = ids
      .map((id) => document.getElementById(id))
      .find((b) => b !== null && b.getClientRects().length > 0);
    if (button) button.focus();
    else menuBack(barMenuId('frame-actions'))();
  };
  // from is the button the choosing started by, which the focus goes back to as it ends (Escape)
  const from = useRef('comments-show');
  const endChoosing = () => {
    setChoosing(false);
    focusBar(from.current, 'comments-show');
  };
  // paneOpen: the pane is drawn. In a wide window the pane closing ends the choosing Add a comment started in it, which
  // nothing would show else; in a narrow one the pane is closed to choose, the menu's item showing it
  const [paneOpen, setPaneOpen] = useState(false);
  const [wasOpen, setWasOpen] = useState(false);
  if (paneOpen !== wasOpen) {
    setWasOpen(paneOpen);
    if (!paneOpen && choosing && !narrow) setChoosing(false);
  }
  const onPane = useCallback(
    (open: boolean) => {
      link.pane(open);
      setPaneOpen(open);
    },
    [link],
  );
  // The choosing ends as the page shown takes no comment: another page or an older version, or the latest drawn anew to
  // one of no places kept
  const { slug: answeredSlug, page: answered } = useStore(answers.state);
  const able = answered?.commentable;
  const canChoose = answerable && able === 'yes' && answeredSlug === at.slug;
  if (choosing && !canChoose) setChoosing(false);
  // Escape pressed in this page ends the choosing too, unless it closes a modal or a menu first (in capture, before the
  // menu's own listener closes it)
  const escapeChoosing = useEffectEvent((e: KeyboardEvent) => {
    if (e.key !== 'Escape' || composing(e) || !freeToOpen() || menus.open.get() !== null) return;
    endChoosing();
  });
  useEffect(() => {
    if (!choosing) return undefined;
    document.addEventListener('keydown', escapeChoosing, true);
    return () => {
      document.removeEventListener('keydown', escapeChoosing, true);
    };
  }, [choosing]);
  const ask: FrameAsk = {
    served: (mark, to) => {
      link.served(at.slug, mark, to, answerable);
    },
    open: (id) => {
      setAsked((was) => ({ id, n: (was?.n ?? 0) + 1 }));
    },
    left: link.left,
    choosing: () => choosing,
    comment: (pointer) => {
      setChoosing(false);
      chosen.current++;
      setDraft({ pointer, n: chosen.current });
    },
    endChoosing,
  };
  const commentCount = answered?.comments?.length ?? 0;
  // Once there is a comment, or one is begun, Comments opens the pane at them, and Add a comment in it chooses
  const opens = commentCount > 0 || draft !== null;
  const commentItem =
    able === 'yes' || able === 'redraw' || able === 'large'
      ? {
          words: commentCount > 0 ? t('ui_comment_count', commentCount) : t('ui_comment_title'),
          // Shown pressed while choosing, however it started: pressed then, it ends the choosing (the pane closed to choose)
          choosing: able === 'yes' && (!opens || choosing) ? choosing : undefined,
          onSelect: () => {
            if (choosing) setChoosing(false);
            else barPress();
          },
        }
      : undefined;
  // The bar's Comments: on a page that takes none yet, the pane's comments' tab tells why
  const barPress = () => {
    if (opens || answers.state.get().page?.commentable !== 'yes') setSeen((n) => n + 1);
    else commentPress('comments-show');
  };
  // commentPress starts or ends the choosing of a place: Comments of a page of no comment, or the pane's Add a comment
  const commentPress = (by: string) => {
    from.current = by;
    if (choosing) setChoosing(false);
    else if (written && draft) {
      // Back to the comment begun, which the pane shows at its words
      chosen.current++;
      setDraft({ pointer: draft.pointer, n: chosen.current });
      setHeldBack((n) => n + 1);
    } else {
      // Over the page in a narrow window, the pane is out of the way of the places
      if (narrow) show(false);
      setChoosing(true);
    }
  };

  const name = (at.file || a?.title) ?? framed;
  useEffect(() => {
    document.title = `${name} · floe`;
  }, [name]);
  const list = listHref(listQuery.savedList());
  return (
    <>
      <Bar
        screen="frame"
        from={back.to}
        brand={list}
        back={<BackLink id="back" up={up} label={words} word={back.task} narrowOnly={back.to !== 'task'} />}
        listUp={back.to === 'pages' ? up : undefined}
        taskUp={back.to === 'tasks' ? up : undefined}
        lead={
          <>
            <FrameHead page={page} file={at.file} />
            {read ? <VersionSelect at={page ? at : null} page={a} framed /> : null}
          </>
        }
        actions={
          page ? (
            <>
              {found && !at.file ? (
                <AnswerButton
                  answers={answers}
                  to={answerable ? undefined : { href: pageHref({ slug: at.slug }), label: 'ui_answer_latest' }}
                  onPress={() => {
                    setPressed((n) => n + 1);
                  }}
                />
              ) : null}
              {answerable ? (
                <CommentButton
                  answers={answers}
                  opens={opens}
                  choosing={choosing}
                  paneOpen={paneOpen}
                  onPress={barPress}
                />
              ) : null}
              <BarActions
                id="frame-actions"
                place="frame"
                page={page}
                at={at}
                diffing={diff}
                openers={openers}
                comment={answerable ? commentItem : undefined}
              />
            </>
          ) : null
        }
        search={
          <SearchBox
            hidden={!seeking}
            go={(q) => {
              go(listSearchHref(q));
            }}
          />
        }
        seeking={seeking}
        onFind={openFind}
        onHelp={() => {
          openHelp('start');
        }}
        onSettings={openSettings}
      />
      <TagLine id="frame-tags" page={page} hidden={!page || Boolean(at.file) || diff} onEdit={openers.onTags} />
      <SideTree folder={page && at.file ? page : null} file={at.file} />
      {read ? (
        <div className="print:hidden">
          <VersionNote at={page ? at : null} page={a} />
          <PageNote slug={page ? at.slug : undefined} />
        </div>
      ) : null}
      <FramePage at={at} found={found} diff={diff} name={name} keys={keyNames} onKey={onKey} ask={ask} />
      {/* What to do while choosing, read out as it starts; that a comment is begun, at each press that goes back to it */}
      <p id="comments-choosing" aria-live="polite" className="sr-only">
        {choosing ? t('ui_comment_choosing') : ''}
        {!choosing && written && heldBack > 0 ? <span key={heldBack}>{t('ui_comment_written')}</span> : null}
      </p>
      <AnswerPane
        answers={answers}
        answer={answerable}
        pressed={pressed}
        arrived={arrived}
        asked={asked}
        draft={draft}
        onDraftDone={() => {
          setDraft(null);
        }}
        onDraftWritten={setWritten}
        seen={seen}
        choosing={choosing}
        onAdd={() => {
          commentPress('comments-add');
        }}
        onClosed={() => {
          focusBar('answers-show', 'comments-show');
        }}
        onShow={link.show}
        onPlace={link.showPlace}
        onPane={onPane}
      />
      <DiffView page={diffOf} hidden={!found || !diff} keys={keyNames} onKey={onKey} />
      <NotFound page={a} slug={framed} back={list} hidden={!seeking} />
      {/* Printed in place of the page, which an iframe prints one screen of, but where the page is not found: that
          prints its words */}
      {seeking ? null : (
        <p id="print-alone" className="m-8 hidden text-fg print:block">
          <span id="print-alone-text">{t('ui_print_alone', t('ui_open_raw'))}</span>{' '}
          <TextLink id="print-raw" tone="inherit" href={new URL(rawHref(at), here().href).href}>
            {new URL(rawHref(at), here().href).href}
          </TextLink>
        </p>
      )}
      {modals}
    </>
  );
}
