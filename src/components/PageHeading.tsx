type PageHeadingProps = {
  eyebrow: string;
  title: string;
  description: string;
};

function PageHeading({ eyebrow, title, description }: PageHeadingProps) {
  return (
    <div className="mb-7">
      <p className="mb-1 text-xs font-bold uppercase tracking-[0.12em] text-leaf">{eyebrow}</p>
      <h1 className="display-font text-[27px] font-extrabold tracking-[-0.7px] sm:text-[32px]">{title}</h1>
      <p className="mt-2 max-w-2xl text-sm leading-6 text-muted">{description}</p>
    </div>
  );
}

export { PageHeading };
