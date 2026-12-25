const servers = ['api', 'storefront', 'worker', 'postgres'];
const lights = [0, 1, 2];

export function ServerRack() {
  return (
    <div aria-hidden="true" className="absolute -right-24 -bottom-3 hidden w-[440px] gap-2 md:grid">
      {servers.map((server, row) => (
        <span
          key={server}
          className="border-night/10 ease-glide flex h-[68px] items-center gap-2 rounded-xl border bg-white px-5 transition-transform duration-700 group-hover/card:-translate-x-6"
          style={{ transitionDelay: `${row * 60}ms` }}
        >
          {lights.map((light) => (
            <span
              key={light}
              className="animate-activity size-2 rounded-full bg-[#5e55d6]"
              style={{ animationDelay: `${row * 300 + light * 220}ms` }}
            />
          ))}
          <span className="bg-night/8 ml-3 h-1.5 w-32 rounded-full" />
        </span>
      ))}
    </div>
  );
}
