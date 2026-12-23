import Link from "next/link";
export function Brand({light=false}:{light?:boolean}){
  return <Link href="/" className="brand" aria-label="Project Asha home">
    <span className="brand-mark" aria-hidden="true" />
    <span><span className="brand-name" style={{color:light?"white":undefined}}>ASHA</span><span className="brand-sub">Search. Verify. Respond.</span></span>
  </Link>
}
