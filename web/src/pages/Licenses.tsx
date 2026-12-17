import { useEffect, useState } from "react";

/** The app's own license and those of the libraries built into it. They ask
 *  for their notices to travel with every copy, so the texts are part of the
 *  program. "make licenses" writes the file. */
export default function Licenses() {
  const [text, setText] = useState<string | null>(null);

  useEffect(() => {
    fetch("/licenses.txt")
      .then((r) => (r.ok ? r.text() : Promise.reject(new Error(r.statusText))))
      .then(setText)
      .catch(() => setText("Die Lizenztexte ließen sich nicht laden."));
  }, []);

  if (text === null) return <p className="hint">Lizenzen werden geladen …</p>;

  return (
    <pre className="card p-4 font-mono text-[0.7rem] leading-relaxed break-words whitespace-pre-wrap">
      {text}
    </pre>
  );
}
