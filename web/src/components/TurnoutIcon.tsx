import weiche from "../assets/weiche.png";

/** The turnout symbol of the universal handheld itself, freed of its
 *  background, so the key carries the original's pictogram rather than a
 *  drawing of mine. Nearly square, which suits a round key. */
export default function TurnoutIcon({ className = "" }: { className?: string }) {
  return <img src={weiche} alt="" aria-hidden="true" className={`object-contain ${className}`} />;
}
