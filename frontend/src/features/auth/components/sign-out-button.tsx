import { Button } from "@/components/primitives/button"
import { useSignOutMutation } from "../hooks/sign-out.mutation"

export function SignOutButton() {
	const signOut = useSignOutMutation()
	return (
		<Button variant="secondary" loading={signOut.isPending} onClick={() => signOut.mutate()}>
			Sign out
		</Button>
	)
}
