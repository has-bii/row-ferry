import { useSelector } from "@tanstack/react-form"
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/primitives/field"
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "@/components/primitives/select"
import { useFieldContext } from "."
import { errorText } from "./error-text"
import { useIsSubmitting } from "./use-is-submitting"

type SelectFieldProps<T extends string> = {
	items: { value: T; label: string }[]
	label?: string
	description?: string
	placeholder?: string
}

export function SelectField<T extends string>({
	items,
	label,
	description,
	placeholder,
}: SelectFieldProps<T>) {
	const field = useFieldContext<T>()
	const errors = useSelector(field.store, (state) => state.meta.errors)
	const isSubmitting = useIsSubmitting()

	const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid

	return (
		<Field name={field.name} invalid={isInvalid} disabled={isSubmitting}>
			{label && <FieldLabel>{label}</FieldLabel>}
			<Select
				items={items}
				value={field.state.value}
				onValueChange={(value) => value && field.handleChange(value)}
				onOpenChange={(open) => !open && field.handleBlur()}
			>
				<SelectTrigger className="max-w-none">
					<SelectValue placeholder={placeholder} />
				</SelectTrigger>
				<SelectContent>
					{items.map((item) => (
						<SelectItem key={item.value} value={item.value}>
							{item.label}
						</SelectItem>
					))}
				</SelectContent>
			</Select>
			{isInvalid ? (
				<FieldError match>{errorText(errors)}</FieldError>
			) : (
				description && <FieldDescription>{description}</FieldDescription>
			)}
		</Field>
	)
}
