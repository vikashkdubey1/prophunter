using UnityEngine;
using UnityEngine.Rendering;
using UnityEngine.Rendering.Universal;

namespace PropHunt.Platform.Input
{
    /// <summary>
    /// Picks a URP asset + dynamic-resolution scale at startup based on the
    /// current device tier. Detection is conservative: anything we can't
    /// confidently bucket gets a "safe" mid tier so we don't accidentally
    /// crank settings on weaker hardware.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class QualityProfile : MonoBehaviour
    {
        public enum Tier { HighPC, MidPC, iPadPro, iPadAir, LowAndroid }

        [System.Serializable]
        public struct TierProfile
        {
            public Tier Tier;
            public UniversalRenderPipelineAsset URPAsset;
            [Tooltip("Dynamic resolution scale in [0, 1]. 1 = native; 0 leaves it untouched.")]
            [Range(0f, 1f)] public float DynamicResolutionScale;
        }

        [SerializeField] private TierProfile[] _profiles;

        public Tier ActiveTier { get; private set; }

        private void Awake()
        {
            ActiveTier = DetectTier();
            ApplyTier(ActiveTier);
            Debug.Log($"[QualityProfile] tier={ActiveTier} device='{SystemInfo.deviceModel}' vram={SystemInfo.graphicsMemorySize}MB");
        }

        public static Tier DetectTier()
        {
#if UNITY_IOS
            // SystemInfo.deviceModel returns identifiers like "iPad13,8" (Pro 12.9 5th gen)
            // or "iPad13,1" (Air 4). The "13," / "14," generations are the M1/M2 Pros.
            string model = SystemInfo.deviceModel ?? "";
            if (model.StartsWith("iPad13,") || model.StartsWith("iPad14,") || model.StartsWith("iPad15,") || model.StartsWith("iPad16,"))
            {
                // Pro generations typically have ≥6 GB RAM and an M-series SoC.
                return SystemInfo.systemMemorySize >= 6000 ? Tier.iPadPro : Tier.iPadAir;
            }
            return Tier.iPadAir;
#elif UNITY_ANDROID
            // Real Android tiering needs an SoC table; for Phase 8 we fall
            // back to the safe low tier and let Phase 10 telemetry inform a
            // proper bucket list. Override locally if you have a known-good
            // device.
            return Tier.LowAndroid;
#else
            int vram = SystemInfo.graphicsMemorySize; // MB; 0 if unknown.
            return vram >= 6000 ? Tier.HighPC : Tier.MidPC;
#endif
        }

        private void ApplyTier(Tier tier)
        {
            for (int i = 0; i < _profiles.Length; i++)
            {
                if (_profiles[i].Tier != tier) continue;

                if (_profiles[i].URPAsset != null)
                {
                    GraphicsSettings.defaultRenderPipeline = _profiles[i].URPAsset;
                    QualitySettings.renderPipeline = _profiles[i].URPAsset;
                }
                if (_profiles[i].DynamicResolutionScale > 0f)
                {
                    float s = _profiles[i].DynamicResolutionScale;
                    ScalableBufferManager.ResizeBuffers(s, s);
                }
                return;
            }

            Debug.LogWarning($"[QualityProfile] No profile authored for tier {tier}; URP asset / dynamic resolution unchanged.");
        }
    }
}
