import { Avatar } from "@/app/avatar";

/** RankLine is one line of a ranking: place, avatar, name and a short note. The viewer's own line stands out. */
export function RankLine(props: {
  place: number;
  player: string;
  name: string;
  you: string;
  avatars: Record<string, string>;
  children: React.ReactNode;
}) {
  return (
    <li
      className={`flex items-center gap-3 rounded-full border-[3px] border-ink py-1 pr-4 pl-1 ${
        props.player === props.you ? "bg-lilac" : "bg-card"
      }`}
    >
      <span className="ink-text-sm grid size-9 shrink-0 place-items-center rounded-full border-[3px] border-ink bg-grape font-display text-lg font-bold">
        {props.place}
      </span>
      <Avatar id={props.avatars[props.player] ?? ""} size={28} />
      <span className="min-w-0 flex-1 truncate font-bold">{props.name}</span>
      <span className="shrink-0 text-sm font-bold">{props.children}</span>
    </li>
  );
}
