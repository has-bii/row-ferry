import type { TablerIcon, IconProps as TablerIconProps } from "@tabler/icons-react"

export type IconProps = Omit<TablerIconProps, "stroke" | "ref"> & { icon: TablerIcon }

export function Icon({ icon: Glyph, size = 16, ...props }: IconProps) {
	return <Glyph size={size} aria-hidden {...props} />
}
