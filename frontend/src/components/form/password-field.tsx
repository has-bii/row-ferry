import { IconEye, IconEyeOff } from "@tabler/icons-react"
import { useSelector } from "@tanstack/react-form"
import { Toggle } from "@ui-sdk/react/toggle"
import { type ComponentProps, useState } from "react"
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/primitives/field"
import { Icon } from "@/components/primitives/icon"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/primitives/input-group"
import { useFieldContext } from "."
import { errorText } from "./error-text"
import { useIsSubmitting } from "./use-is-submitting"

type PasswordFieldProps = Omit<ComponentProps<typeof InputGroupInput>, "type"> & {
	label?: string
	description?: string
}

export function PasswordField({ label, description, ...props }: PasswordFieldProps) {
	const field = useFieldContext<string>()
	const errors = useSelector(field.store, (state) => state.meta.errors)
	const isSubmitting = useIsSubmitting()
	const [visible, setVisible] = useState(false)

	const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid

	return (
		<Field name={field.name} invalid={isInvalid} disabled={isSubmitting}>
			{label && <FieldLabel htmlFor={field.name}>{label}</FieldLabel>}
			<InputGroup>
				<InputGroupInput
					{...props}
					id={field.name}
					name={field.name}
					type={visible ? "text" : "password"}
					value={field.state.value}
					onBlur={field.handleBlur}
					onChange={(e) => field.handleChange(e.target.value)}
				/>
				<InputGroupAddon>
					<Toggle
						aria-label={`Show ${label?.toLowerCase() ?? "password"}`}
						pressed={visible}
						onPressedChange={setVisible}
						disabled={isSubmitting}
						className="flex size-6 cursor-pointer items-center justify-center rounded-sm text-muted-foreground outline-none transition-colors duration-150 ease-out hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:hover:text-muted-foreground"
					>
						<Icon icon={visible ? IconEyeOff : IconEye} />
					</Toggle>
				</InputGroupAddon>
			</InputGroup>
			{isInvalid ? (
				<FieldError match>{errorText(errors)}</FieldError>
			) : (
				description && <FieldDescription>{description}</FieldDescription>
			)}
		</Field>
	)
}
