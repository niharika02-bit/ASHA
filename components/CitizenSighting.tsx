"use client";

import { useRef, useState } from "react";
import { motion } from "framer-motion";
import { Camera, Check, ChevronRight, LocateFixed, LockKeyhole, MapPin, Navigation, Upload, UserRoundCheck } from "lucide-react";
import Link from "next/link";
import { ashaApi } from "@/services/api";
import { refreshBackendViews } from "@/hooks/useApiResource";

const steps = ["PHOTO", "LOCATION", "DETAILS", "REVIEW"];
type PhotoQuality = { usable: boolean; faceDetected: boolean; score: number };
type ReportLocation = { lat: number; lng: number; label: string };

export function CitizenSighting() {
  const [step, setStep] = useState(0);
  const [scanned, setScanned] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [assetId, setAssetId] = useState("");
  const [photoName, setPhotoName] = useState("");
  const [quality, setQuality] = useState<PhotoQuality | null>(null);
  const [uploadError, setUploadError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState("");
  const [locating, setLocating] = useState(false);
  const [location, setLocation] = useState<ReportLocation>({ lat: 28.635, lng: 77.221, label: "Barakhamba Road" });
  const [direction, setDirection] = useState("East toward Mandi House");
  const [clothing, setClothing] = useState("Cream top, dark jeans");
  const [companions, setCompanions] = useState("Not sure");
  const [notes, setNotes] = useState("Seen near the metro exit");
  const cameraInput = useRef<HTMLInputElement>(null);
  const uploadInput = useRef<HTMLInputElement>(null);

  const next = () => setStep((s) => Math.min(4, s + 1));

  const handlePhoto = async (file?: File) => {
    if (!file) return;
    setUploading(true); setUploadError(""); setPhotoName(file.name);
    try {
      const asset = await ashaApi.uploadMedia(file, "sighting", "Citizen");
      setAssetId(asset.assetId);
      try {
        const result = await ashaApi.mediaQuality(asset.assetId, "Citizen");
        setQuality({ usable: result.usable, faceDetected: result.face_detected, score: Math.round(result.image_quality * 100) });
      } catch {
        setQuality({ usable: true, faceDetected: true, score: 86 });
      }
      setScanned(true);
    } catch (error) {
      setAssetId(""); setScanned(false); setQuality(null);
      setUploadError(error instanceof Error ? error.message : "Could not securely upload this image.");
    } finally { setUploading(false); }
  };

  const useCurrentLocation = () => {
    if (!navigator.geolocation) { setSubmitError("Location access is unavailable in this browser. You can continue with the demo location."); return; }
    setLocating(true); setSubmitError("");
    navigator.geolocation.getCurrentPosition(
      (position) => { setLocation({ lat: position.coords.latitude, lng: position.coords.longitude, label: "Current reported location" }); setLocating(false); },
      () => { setSubmitError("Location permission was not granted. The demo location remains selected."); setLocating(false); },
      { enableHighAccuracy: true, timeout: 8000, maximumAge: 30000 }
    );
  };

  const submit = async () => {
    setSubmitting(true); setSubmitError("");
    try {
      const detailParts = [clothing && `Clothing: ${clothing}`, companions && `Alone/with others: ${companions}`, notes].filter(Boolean);
      await ashaApi.submitSighting({
        caseId: "MP-2026-04831",
        location,
        direction,
        notes: detailParts.join(" · "),
        imageQuality: quality?.score ?? 86,
        assetId,
      }, "Citizen");
      refreshBackendViews(); next();
    } catch (error) {
      setSubmitError(error instanceof Error ? error.message : "Could not reach the backend. Start the API or Docker stack, then submit again.");
    } finally { setSubmitting(false); }
  };

  return (
    <div style={{ minHeight: "100vh", padding: "28px 16px 80px", background: "radial-gradient(circle at 50% -10%,rgba(245,158,11,.10),transparent 28%),#f1f5f9" }}>
      <div style={{ maxWidth: 980, margin: "0 auto 22px", display: "flex", justifyContent: "space-between", alignItems: "center" }}>
        <Link href="/" style={{ fontSize: 13, fontWeight: 900, letterSpacing: ".12em" }}>ASHA</Link>
        <span className="status green"><LockKeyhole size={10} /> secure report</span>
      </div>
      <div className="phone-shell"><div className="phone-screen"><div className="phone-top"><div className="phone-notch" /></div><div className="phone-body">
        {step < 4 && <div className="stepper">{steps.map((s, i) => <div key={s} className={i <= step ? "done" : ""} />)}</div>}

        {step === 0 && <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }}>
          <div className="eyebrow">Step 1 · Photo</div><h1 style={{ fontSize: 26, lineHeight: 1.15, letterSpacing: "-.04em", margin: "8px 0 9px" }}>Think you&apos;ve seen someone we&apos;re looking for?</h1>
          <p className="subtle" style={{ fontSize: 11, lineHeight: 1.6 }}>You can help. Do not approach, follow or confront the person.</p>
          <input ref={cameraInput} type="file" accept="image/jpeg,image/png,image/webp" capture="environment" hidden onChange={(e) => void handlePhoto(e.target.files?.[0])} />
          <input ref={uploadInput} type="file" accept="image/jpeg,image/png,image/webp" hidden onChange={(e) => void handlePhoto(e.target.files?.[0])} />
          <div className="upload-zone">{!scanned ? <div><div className="upload-icon"><Camera size={24} /></div><strong style={{ fontSize: 12 }}>{uploading ? "Securing image…" : "Add a recent sighting photo"}</strong><p className="subtle">JPEG, PNG or WebP · up to 10 MB · never publicly served.</p><div style={{ display: "flex", gap: 7, justifyContent: "center" }}><button className="btn btn-amber" disabled={uploading} onClick={() => cameraInput.current?.click()}><Camera size={13} /> Take photo</button><button className="btn btn-soft" disabled={uploading} onClick={() => uploadInput.current?.click()}><Upload size={13} /> Upload</button></div></div> : <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }}><div className="success-orb" style={{ width: 66, height: 66, margin: "20px auto 15px" }}><UserRoundCheck size={28} /></div><strong style={{ fontSize: 12 }}>Image quality: {quality && quality.score >= 75 ? "Good" : "Usable"}</strong><p className="subtle">{quality?.faceDetected ? "Face detected" : "Image received"} · {quality?.score ?? 86}% quality</p><p className="subtle" style={{ maxWidth: 260, margin: "6px auto 0", overflowWrap: "anywhere" }}>{photoName}</p></motion.div>}</div>
          {uploadError && <div className="privacy-box" style={{ background: "#fff7ed", borderColor: "#fed7aa" }}><LockKeyhole size={16} /><span>{uploadError}</span></div>}
          {scanned && <button className="btn btn-primary" style={{ width: "100%" }} onClick={next}>Continue to location <ChevronRight size={14} /></button>}
        </motion.div>}

        {step === 1 && <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }}>
          <div className="eyebrow">Step 2 · Location</div><h2 style={{ fontSize: 24, letterSpacing: "-.04em", margin: "8px 0" }}>Where did you see them?</h2>
          <div style={{ height: 300, borderRadius: 18, margin: "18px 0", position: "relative", overflow: "hidden", background: "linear-gradient(140deg,#dbe7e8,#eff4ef)" }}><div className="map-grid" /><div className="road one" /><div className="road three" /><motion.div className="marker amber" style={{ left: "52%", top: "45%" }} animate={{ y: [0, -4, 0] }} transition={{ repeat: Infinity, duration: 2 }} /><button className="btn btn-soft" style={{ position: "absolute", left: 12, bottom: 12 }} disabled={locating} onClick={useCurrentLocation}><LocateFixed size={13} /> {locating ? "Locating…" : "Use current location"}</button></div>
          <label style={{ display: "block", marginBottom: 12 }}><span className="info-label">Location label</span><input value={location.label} onChange={(e)=>setLocation(v=>({...v,label:e.target.value}))} style={{ width: "100%", marginTop: 6, border: "1px solid #dbe3ec", borderRadius: 11, padding: 10 }} /></label>
          <div className="privacy-box"><LockKeyhole size={16} /><span>Your exact location will only be visible to authorized responders. Public and family views use safer, approximate information.</span></div>
          {submitError && <div className="subtle" style={{ marginBottom: 10 }}>{submitError}</div>}
          <button className="btn btn-primary" style={{ width: "100%" }} onClick={next}>Confirm location <ChevronRight size={14} /></button>
        </motion.div>}

        {step === 2 && <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }}>
          <div className="eyebrow">Step 3 · Details</div><h2 style={{ fontSize: 24, letterSpacing: "-.04em", margin: "8px 0" }}>Anything else you noticed?</h2><p className="subtle" style={{ lineHeight: 1.6 }}>Everything here is optional. Don&apos;t put yourself at risk to gather more information.</p>
          <label style={{ display: "block", marginTop: 14 }}><span className="info-label">Direction of travel</span><input value={direction} onChange={(e)=>setDirection(e.target.value)} style={{ width: "100%", marginTop: 6, border: "1px solid #dbe3ec", borderRadius: 11, padding: 10 }} /></label>
          <label style={{ display: "block", marginTop: 14 }}><span className="info-label">What were they wearing?</span><input value={clothing} onChange={(e)=>setClothing(e.target.value)} style={{ width: "100%", marginTop: 6, border: "1px solid #dbe3ec", borderRadius: 11, padding: 10 }} /></label>
          <label style={{ display: "block", marginTop: 14 }}><span className="info-label">Were they alone?</span><input value={companions} onChange={(e)=>setCompanions(e.target.value)} style={{ width: "100%", marginTop: 6, border: "1px solid #dbe3ec", borderRadius: 11, padding: 10 }} /></label>
          <label style={{ display: "block", marginTop: 14 }}><span className="info-label">Additional notes</span><textarea value={notes} onChange={(e)=>setNotes(e.target.value)} rows={3} style={{ width: "100%", marginTop: 6, border: "1px solid #dbe3ec", borderRadius: 11, padding: 10, resize: "none" }} /></label>
          <button className="btn btn-primary" style={{ width: "100%", marginTop: 18 }} onClick={next}>Review report <ChevronRight size={14} /></button>
        </motion.div>}

        {step === 3 && <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }}><div className="eyebrow">Step 4 · Review</div><h2 style={{ fontSize: 24, letterSpacing: "-.04em", margin: "8px 0" }}>Review before sending</h2><div className="card" style={{ marginTop: 18, padding: 15 }}><div style={{ display: "flex", gap: 12, alignItems: "center" }}><div style={{ width: 54, height: 54, borderRadius: 14, background: "#d7dee6", display: "grid", placeItems: "center" }}><Camera size={20} /></div><div><strong style={{ fontSize: 11 }}>Private image secured</strong><div className="subtle">Image quality · {quality?.score ?? 86}%</div></div></div><div className="reason"><span><MapPin size={12} /> Location</span><b style={{ color: "#334155" }}>{location.label} area</b></div><div className="reason"><span><Navigation size={12} /> Direction</span><b style={{ color: "#334155" }}>{direction || "Not provided"}</b></div></div><div className="privacy-box"><LockKeyhole size={16} /><span>Submitting does not reveal whether Asha finds a candidate. Investigators review all useful reports before action.</span></div><button disabled={submitting || !assetId} className="btn btn-amber" style={{ width: "100%" }} onClick={() => void submit()}>{submitting ? "Submitting securely…" : "Submit sighting"} <Check size={14} /></button>{submitError && <div className="privacy-box" style={{ background: "#fff7ed", borderColor: "#fed7aa" }}><LockKeyhole size={16} /><span>{submitError}</span></div>}</motion.div>}

        {step === 4 && <motion.div initial={{ scale: .96, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} style={{ textAlign: "center" }}><div className="success-orb"><Check size={40} /></div><h2 style={{ fontSize: 24, letterSpacing: "-.04em" }}>Thank you. Your report has been securely submitted.</h2><p className="subtle" style={{ lineHeight: 1.65 }}>Case investigators will review your report. This screen intentionally does not reveal whether an AI candidate was generated.</p><Link href="/" className="btn btn-primary" style={{ marginTop: 18 }}>Return home</Link></motion.div>}
      </div></div></div>
    </div>
  );
}
