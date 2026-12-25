export function PipelineArrow({ filled }: { filled: boolean }) {
  return (
    <span aria-hidden="true" className="relative block h-px w-full bg-[#3e4046]">
      <span
        className={`bg-iris ease-glide absolute inset-0 origin-left transition-transform ${filled ? 'scale-x-100 duration-500' : 'scale-x-0 duration-300'}`}
      />
      <span
        className={`absolute -top-[3px] right-0 border-y-[3.5px] border-l-[5px] border-y-transparent transition-colors duration-300 ${filled ? 'border-l-iris delay-300' : 'border-l-haze'}`}
      />
    </span>
  );
}
