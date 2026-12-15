import { Link } from "react-router-dom";

/** Setting the layout up is deliberately a desk job: the editors need room,
 *  and nobody wants to assign turnout addresses on a phone while standing at
 *  the layout. The pages still work, but they say what they are. */
export default function DesktopOnly({ children }: { children: React.ReactNode }) {
  return (
    <>
      <p className="card mb-4 px-4 py-3 text-sm lg:hidden">
        Die Einrichtung ist für große Bildschirme gedacht. Auf dem Handy lässt sie sich bedienen,
        bequem ist sie dort nicht —{" "}
        <Link to="/" className="font-semibold text-lgb-red underline">
          zurück zu den Steuerungen
        </Link>
        .
      </p>
      {children}
    </>
  );
}
