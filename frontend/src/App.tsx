import React, { useState, useEffect } from "react";
import { Activity, Bell, FileText, Server, AlertTriangle, ChevronRight, Monitor } from "lucide-react";
import { GetLatestStats, GetRecentAlerts, GetRecentLogs } from "../wailsjs/go/main/App";
import { EventsOn } from "../wailsjs/runtime/runtime";

function App() {
  const [activeTab, setActiveTab] = useState("dashboard");
  const [stats, setStats] = useState({ cpu_usage: 0, ram_usage: 0, disk_usage: 0 });
  const [alerts, setAlerts] = useState<any[]>([]);
  const [logs, setLogs] = useState<any[]>([]);

  const fetchData = async () => {
    try {
      const s = await GetLatestStats();
      if (s) setStats(s);

      const a = await GetRecentAlerts();
      if (a) setAlerts(a);

      const l = await GetRecentLogs();
      if (l) setLogs(l);
    } catch (e) {
      console.error("Error fetching data:", e);
    }
  };

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 5000); // Fetch every 5s

    EventsOn("new_alert", (alert: any) => {
      setAlerts((prev: any) => [alert, ...prev]);
    });

    return () => clearInterval(interval);
  }, []);

  return (
    <div className="flex h-screen bg-[#000000] text-gray-200 overflow-hidden font-sans">
      {/* Sidebar Navigation */}
      <aside className="w-64 border-r border-gray-800 bg-[#0a0a0a] flex flex-col p-4 space-y-2">
        <div className="flex items-center space-x-2 text-white font-semibold text-lg mb-8 p-2">
          <Monitor className="text-blue-500 w-6 h-6" />
          <span>SecDashboard</span>
        </div>

        <div className="space-y-1">
          <NavItem icon={Activity} label="Dashboard" isActive={activeTab === "dashboard"} onClick={() => setActiveTab("dashboard")} />
          <NavItem icon={Bell} label="Alerts" count={alerts.length} isActive={activeTab === "alerts"} onClick={() => setActiveTab("alerts")} />
          <NavItem icon={FileText} label="Access Logs" isActive={activeTab === "logs"} onClick={() => setActiveTab("logs")} />
        </div>
      </aside>

      {/* Main Content Area */}
      <main className="flex-1 overflow-y-auto p-8 bg-[#000000]">
        <div className="max-w-5xl mx-auto space-y-8">
          {activeTab === "dashboard" && <DashboardView stats={stats} alerts={alerts} />}
          {activeTab === "alerts" && <AlertsView alerts={alerts} />}
          {activeTab === "logs" && <LogsView logs={logs} />}
        </div>
      </main>
    </div>
  );
}

// Subcomponents

function NavItem({ icon: Icon, label, isActive, onClick, count }: any) {
  return (
    <button
      onClick={onClick}
      className={`flex items-center justify-between px-4 py-2.5 rounded-md transition-colors text-sm font-medium ${
        isActive ? "bg-blue-600/10 text-blue-500 border border-blue-500/20" : "text-gray-400 hover:bg-gray-800 hover:text-gray-100 border border-transparent"
      }`}
    >
      <div className="flex items-center space-x-3">
        <Icon className="w-4 h-4" />
        <span>{label}</span>
      </div>
      {count !== undefined && count > 0 && (
        <span className="bg-red-500/10 text-red-500 py-0.5 px-2 rounded-full text-xs font-bold border border-red-500/20">
          {count}
        </span>
      )}
    </button>
  );
}

function DashboardView({ stats, alerts }: any) {
  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-white tracking-tight">System Overview</h1>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <StatCard title="CPU Usage" value={`${stats.cpu_usage.toFixed(1)}%`} icon={Activity} />
        <StatCard title="Memory Usage" value={`${stats.ram_usage.toFixed(1)}%`} icon={Server} />
        <StatCard title="Disk Usage" value={`${stats.disk_usage.toFixed(1)}%`} icon={Server} />
      </div>

      <div className="pt-6">
        <h2 className="text-xl font-semibold text-white mb-4">Recent Alerts</h2>
        <div className="bg-[#0a0a0a] border border-gray-800 rounded-lg overflow-hidden">
          {alerts.length === 0 ? (
            <div className="p-8 text-center text-gray-500 text-sm">No recent anomalies detected.</div>
          ) : (
            <div className="divide-y divide-gray-800">
              {alerts.slice(0, 5).map((a: any, i: number) => (
                <div key={i} className="p-4 flex items-start space-x-4">
                  <AlertTriangle className="w-5 h-5 text-red-400 mt-0.5" />
                  <div>
                    <div className="text-sm font-medium text-white">{a.alert_type}</div>
                    <div className="text-sm text-gray-400 mt-1">{a.message}</div>
                    <div className="text-xs text-gray-500 mt-2">{new Date(a.created_at).toLocaleString()}</div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function StatCard({ title, value, icon: Icon }: any) {
  return (
    <div className="bg-[#0a0a0a] border border-gray-800 p-6 rounded-lg flex flex-col space-y-4">
      <div className="flex justify-between items-center text-gray-400">
        <span className="text-sm font-medium">{title}</span>
        <Icon className="w-4 h-4" />
      </div>
      <div className="text-3xl font-bold text-white tracking-tight">{value}</div>
    </div>
  );
}

function AlertsView({ alerts }: any) {
  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-white tracking-tight">System Alerts</h1>

      <div className="bg-[#0a0a0a] border border-gray-800 rounded-lg overflow-hidden">
        {alerts.length === 0 ? (
          <div className="p-8 text-center text-gray-500 text-sm">All clear! No alerts recorded.</div>
        ) : (
          <div className="divide-y divide-gray-800">
            {alerts.map((a: any, i: number) => (
              <div key={i} className="p-4 flex items-start space-x-4 hover:bg-gray-900 transition-colors">
                <AlertTriangle className="w-5 h-5 text-red-400 mt-0.5" />
                <div className="flex-1">
                  <div className="flex justify-between items-start">
                    <div className="text-sm font-medium text-red-400">{a.alert_type}</div>
                    <div className="text-xs text-gray-500">{new Date(a.created_at).toLocaleString()}</div>
                  </div>
                  <div className="text-sm text-gray-300 mt-1">{a.message}</div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

function LogsView({ logs }: any) {
  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-white tracking-tight">Security Access Logs</h1>
      <p className="text-gray-400 text-sm">Real-time auditing of tracked sensitive files.</p>

      <div className="bg-[#0a0a0a] border border-gray-800 rounded-lg overflow-hidden">
        <table className="w-full text-left text-sm text-gray-400">
          <thead className="text-xs text-gray-500 uppercase bg-gray-900/50 border-b border-gray-800">
            <tr>
              <th className="px-6 py-3 font-medium">Timestamp</th>
              <th className="px-6 py-3 font-medium">File Path</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-800">
            {logs.length === 0 ? (
              <tr>
                <td colSpan={2} className="px-6 py-8 text-center">No access events recorded.</td>
              </tr>
            ) : (
              logs.map((l: any, i: number) => (
                <tr key={i} className="hover:bg-gray-900 transition-colors">
                  <td className="px-6 py-4 font-mono text-xs whitespace-nowrap">
                    {new Date(l.created_at).toLocaleString()}
                  </td>
                  <td className="px-6 py-4 font-mono text-blue-400">
                    {l.file_path}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default App;
