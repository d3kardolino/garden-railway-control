import { useNavigate } from "react-router-dom";

/** The navigation bar, in the plainest iOS cut: a hairline under a blurred
 *  strip, the title centred, and on the left either the way back to the
 *  start or — on the start screen itself — the app logo.
 *
 *  The right side stays empty on purpose; it holds the same width as the
 *  left so the title sits in the true middle rather than drifting. */
export default function AppBar({ title, back }: { title: string; back?: boolean }) {
  const navigate = useNavigate();
  return (
    <header className="sticky top-0 z-20 border-b border-black/10 bg-case/85 pt-[env(safe-area-inset-top)] backdrop-blur-lg">
      <div className="mx-auto flex h-12 max-w-3xl items-center px-2">
        <span className="flex w-11 shrink-0 justify-start">
          {back ? (
            <button
              type="button"
              aria-label="Zurück zum Start"
              onClick={() => navigate("/")}
              className="flex h-10 w-10 items-center justify-center rounded-full text-3xl leading-none text-black/60 active:bg-black/5"
            >
              ×
            </button>
          ) : (
            <img src="/icon.svg" alt="" aria-hidden="true" className="h-8 w-8 rounded-[0.5rem]" />
          )}
        </span>
        <span className="min-w-0 flex-1 truncate text-center text-[17px] font-semibold">
          {title}
        </span>
        <span className="w-11 shrink-0" />
      </div>
    </header>
  );
}
