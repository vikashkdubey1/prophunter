using System;
using System.Collections.Generic;
using System.Text;
using UnityEngine;
using UnityEngine.Networking;

namespace PropHunt.Networking.AntiCheat
{
    /// <summary>
    /// Server-only telemetry sink. Validators call <see cref="Report"/>
    /// when they detect (or simply observe) a noteworthy event; this
    /// component batches them and POSTs to telemetry-svc on a flush
    /// interval.
    ///
    /// TELEMETRY_URL and TELEMETRY_INGEST_KEY come from the process
    /// environment (set by the gameserver Dockerfile / Helm chart). When
    /// either is empty the sink degrades to "log only" — useful in the
    /// editor and on dev builds without telemetry-svc reachable.
    /// </summary>
    [DisallowMultipleComponent]
    public sealed class AntiCheatTelemetry : MonoBehaviour
    {
        [SerializeField] private float _flushIntervalSeconds = 5f;
        [SerializeField] private int _maxBatchSize = 100;

        private string _telemetryUrl;
        private string _ingestKey;
        private readonly Queue<Event> _queue = new Queue<Event>();

        public static AntiCheatTelemetry Instance { get; private set; }

        public struct Event
        {
            public string Kind;
            public int? PlayerId;
            public string MatchId;
            public string PayloadJson;
        }

        private void Awake()
        {
            if (Instance != null && Instance != this)
            {
                Debug.LogWarning("[AntiCheatTelemetry] Multiple instances detected; only the first wins.", this);
                return;
            }
            Instance = this;

            _telemetryUrl = Environment.GetEnvironmentVariable("TELEMETRY_URL") ?? "";
            _ingestKey = Environment.GetEnvironmentVariable("TELEMETRY_INGEST_KEY") ?? "";

            if (string.IsNullOrEmpty(_telemetryUrl) || string.IsNullOrEmpty(_ingestKey))
            {
                Debug.LogWarning("[AntiCheatTelemetry] TELEMETRY_URL or TELEMETRY_INGEST_KEY unset; events will be logged only.");
            }

            InvokeRepeating(nameof(Flush), _flushIntervalSeconds, _flushIntervalSeconds);
        }

        private void OnDestroy()
        {
            if (Instance == this) Instance = null;
            CancelInvoke();
        }

        public void Report(Event evt)
        {
            if (_queue.Count >= _maxBatchSize * 10)
            {
                // Apply backpressure: drop oldest if the buffer balloons
                // faster than we can flush.
                _queue.Dequeue();
            }
            _queue.Enqueue(evt);
        }

        private void Flush()
        {
            if (_queue.Count == 0) return;
            if (string.IsNullOrEmpty(_telemetryUrl) || string.IsNullOrEmpty(_ingestKey))
            {
                _queue.Clear(); // log-only mode; drop locally to bound memory.
                return;
            }

            int n = Mathf.Min(_queue.Count, _maxBatchSize);
            StringBuilder sb = new StringBuilder(256 * n);
            sb.Append("{\"events\":[");
            for (int i = 0; i < n; i++)
            {
                if (i > 0) sb.Append(',');
                Event e = _queue.Dequeue();
                sb.Append("{\"kind\":");
                AppendJsonString(sb, e.Kind);
                if (e.PlayerId.HasValue)
                {
                    sb.Append(",\"player_id\":\"client-");
                    sb.Append(e.PlayerId.Value);
                    sb.Append('"');
                }
                if (!string.IsNullOrEmpty(e.MatchId))
                {
                    sb.Append(",\"match_id\":");
                    AppendJsonString(sb, e.MatchId);
                }
                sb.Append(",\"payload\":");
                sb.Append(string.IsNullOrEmpty(e.PayloadJson) ? "{}" : e.PayloadJson);
                sb.Append('}');
            }
            sb.Append("]}");

            UnityWebRequest req = new UnityWebRequest(_telemetryUrl + "/v1/events", UnityWebRequest.kHttpVerbPOST)
            {
                uploadHandler = new UploadHandlerRaw(Encoding.UTF8.GetBytes(sb.ToString())),
                downloadHandler = new DownloadHandlerBuffer(),
            };
            req.SetRequestHeader("Content-Type", "application/json");
            req.SetRequestHeader("X-Ingest-Token", _ingestKey);
            UnityWebRequestAsyncOperation op = req.SendWebRequest();
            op.completed += _ =>
            {
                if (req.result != UnityWebRequest.Result.Success)
                {
                    Debug.LogWarning($"[AntiCheatTelemetry] flush failed: {req.responseCode} {req.error}");
                }
                req.Dispose();
            };
        }

        private static void AppendJsonString(StringBuilder sb, string s)
        {
            sb.Append('"');
            if (!string.IsNullOrEmpty(s))
            {
                for (int i = 0; i < s.Length; i++)
                {
                    char c = s[i];
                    switch (c)
                    {
                        case '"': sb.Append("\\\""); break;
                        case '\\': sb.Append("\\\\"); break;
                        case '\n': sb.Append("\\n"); break;
                        case '\r': sb.Append("\\r"); break;
                        case '\t': sb.Append("\\t"); break;
                        default: sb.Append(c); break;
                    }
                }
            }
            sb.Append('"');
        }
    }
}
