import { Button as ButtonPrimitive } from "@base-ui/react/button"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

// Buttons are ink in every school, so the main action never changes colour and
// never looks like a warning in a school whose colour is maroon.
const buttonVariants = cva(
  "inline-flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-md border px-4 text-sm font-semibold whitespace-nowrap no-underline transition-colors duration-150 select-none disabled:cursor-not-allowed disabled:opacity-55 pointer-coarse:min-h-11 [&_svg]:size-4 [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        default: "border-transparent bg-ink text-paper hover:bg-[#33413b] active:bg-black",
        outline: "border-rule-strong bg-paper text-ink hover:bg-wash active:bg-rule",
        ghost: "border-transparent text-ink hover:bg-wash active:bg-rule",
        destructive: "border-bad bg-paper text-bad hover:bg-bad-wash active:bg-bad active:text-paper",
      },
      size: { default: "h-9", sm: "h-7 px-2.5 text-xs", lg: "h-11 px-6 text-base" },
    },
    defaultVariants: { variant: "default", size: "default" },
  }
)

function Button({
  className,
  variant,
  size,
  pending = false,
  disabled,
  children,
  ...props
}: ButtonPrimitive.Props & VariantProps<typeof buttonVariants> & { pending?: boolean }) {
  return (
    <ButtonPrimitive
      data-slot="button"
      disabled={disabled || pending}
      aria-busy={pending || undefined}
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    >
      {pending && <span aria-hidden className="size-3.5 animate-spin rounded-full border-2 border-current border-r-transparent" />}
      {children}
    </ButtonPrimitive>
  )
}

export { Button, buttonVariants }
