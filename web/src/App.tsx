import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import AppBar from "./components/AppBar";
import DesktopOnly from "./components/DesktopOnly";
import Start from "./pages/Start";
import Setup from "./pages/Setup";
import Locos from "./pages/Locos";
import Consists from "./pages/Consists";
import Controllers from "./pages/Controllers";
import TrackPlanEditor from "./pages/TrackPlanEditor";
import Backup from "./pages/Backup";
import AppLogo from "./pages/AppLogo";
import Cab from "./pages/Cab";
import Interlocking from "./pages/Interlocking";
import BusDebug from "./pages/BusDebug";
import Licenses from "./pages/Licenses";

export default function App() {
  // The cab fills the screen exactly and brings its own top bar. The other
  // pages are plain content: each carries a × back to the start, so there is
  // no bar of links anywhere.
  const path = useLocation().pathname;
  const bare = path.startsWith("/c/");

  // One bar for every page, with the title of the page it sits on.
  const titles: Record<string, string> = {
    "/": "Garden Railway Control",
    "/einrichtung": "Interface",
    "/einrichtung/loks": "Loks",
    "/einrichtung/traktionen": "Doppeltraktionen",
    "/einrichtung/steuerungen": "Steuerungen",
    "/einrichtung/gleisplan": "Gleisplan",
    "/einrichtung/sicherung": "Sicherung",
    "/einrichtung/logo": "App-Logo",
    "/bus": "LGB-Bus",
    "/lizenzen": "Lizenzen",
  };
  if (bare) {
    return (
      <Routes>
        <Route path="/c/:id" element={<Cab />} />
        <Route path="/c/:id/stellwerk" element={<Interlocking />} />
        <Route path="/c/:id/stellwerk/:area" element={<Interlocking />} />
      </Routes>
    );
  }

  return (
    <div className="flex min-h-full flex-col">
      <AppBar title={titles[path] ?? "Garden Railway Control"} back={path !== "/"} />

      <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-5">
        <Routes>
          <Route path="/" element={<Start />} />
          <Route path="/c/:id" element={<Cab />} />
          <Route
            path="/einrichtung"
            element={
              <DesktopOnly>
                <Setup />
              </DesktopOnly>
            }
          />
          <Route
            path="/einrichtung/loks"
            element={
              <DesktopOnly>
                <Locos />
              </DesktopOnly>
            }
          />
          <Route
            path="/einrichtung/sicherung"
            element={
              <DesktopOnly>
                <Backup />
              </DesktopOnly>
            }
          />
          <Route
            path="/einrichtung/gleisplan"
            element={
              <DesktopOnly>
                <TrackPlanEditor />
              </DesktopOnly>
            }
          />
          <Route
            path="/einrichtung/steuerungen"
            element={
              <DesktopOnly>
                <Controllers />
              </DesktopOnly>
            }
          />
          <Route
            path="/einrichtung/traktionen"
            element={
              <DesktopOnly>
                <Consists />
              </DesktopOnly>
            }
          />
          <Route
            path="/einrichtung/logo"
            element={
              <DesktopOnly>
                <AppLogo />
              </DesktopOnly>
            }
          />
          <Route path="/bus" element={<BusDebug />} />
          <Route path="/lizenzen" element={<Licenses />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  );
}
