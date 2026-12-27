import {
	Bell,
	BookOpen,
	Box,
	Coins,
	Diamond,
	Droplet,
	Flower2,
	Layers,
	type LucideIcon,
	Moon,
	PawPrint,
	ShieldBan,
	Sun,
	Waypoints,
} from "lucide-react";

const symbols: Record<string, LucideIcon> = {
	neutral: PawPrint,
	"rune.water": Droplet,
	"rune.power": Diamond,
	"rune.power.late": Diamond,
	lotus: Flower2,
	wisdom: BookOpen,
	bounty: Coins,
	tormentor: Box,
	stack: Layers,
	pull: Waypoints,
	block: ShieldBan,
	night: Moon,
	day: Sun,
};
export function EventIcon({ id }: { id: string }) {
	const Icon = Object.hasOwn(symbols, id) ? symbols[id] : Bell;
	return <Icon aria-hidden className="eventIcon" />;
}
