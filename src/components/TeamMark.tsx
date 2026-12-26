import { useEffect, useState } from "react";

type TeamMarkProps = {
  code: string;
  badgeUrl?: string;
  featured?: boolean;
};

function TeamMark({ code, badgeUrl, featured = false }: TeamMarkProps) {
  const [imageFailed, setImageFailed] = useState(false);

  useEffect(() => {
    setImageFailed(false);
  }, [badgeUrl]);

  return (
    <span
      className={`flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-full border text-[10px] font-extrabold tracking-tight ${
        featured ? "border-white/20 bg-white/15 text-white" : "border-black/[0.07] bg-[#f4f6f3] text-ink/75"
      }`}
    >
      {badgeUrl && !imageFailed ? (
        <img src={badgeUrl} alt="" className="h-full w-full object-contain p-1" onError={() => setImageFailed(true)} />
      ) : code}
    </span>
  );
}

export { TeamMark };
