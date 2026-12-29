'use client';

import { FormEvent, useEffect, useMemo, useState } from 'react';
import RoleDashboard from './role-dashboard';
import { escapeHTML, openPrintableReport } from './print-report';

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

type User = {
  id: number;
  username: string;
  display_name: string;
  nim: string;
  role: string;
  program_type: string;
  period_start: string;
  period_end: string;
  advisor_id: number;
  advisor_name: string;
  company_name: string;
  pic_name: string;
};

type Log = {
  id: number;
  period_id: number;
  activity: string;
  date: string;
  start_time: string;
  end_time: string;
  result: string;
  pic: string;
  updated_at: string;
};

type Summary = {
  id: number;
  period_id: number;
  week_number: number;
  achievement: string;
  problems: string;
  next_plan: string;
  updated_at: string;
};

type Period = {
  id: number;
  user_id: number;
  program_type: string;
  period_start: string;
  period_end: string;
  advisor_id: number;
  advisor_name: string;
  company_name: string;
  pic_name: string;
};

type ProfileForm = {
  nim: string;
  role: string;
  program_type: string;
  period_start: string;
  period_end: string;
  advisor_id: number;
  company_name: string;
  pic_name: string;
};

type Staff = { id: number; username: string; display_name: string };
type Review = {
  id: number;
  student_id: number;
  period_id: number;
  week_number: number;
  grade: number;
  feedback: string;
  reviewed_at: string;
  student_updated_at: string;
};
type FinalReview = { grade: number; comment: string; reviewed_at: string } | null;

type LogForm = Omit<Log, 'id' | 'period_id' | 'updated_at'>;
type SummaryForm = Omit<Summary, 'id' | 'period_id' | 'week_number' | 'updated_at'>;

async function api(path: string, options?: RequestInit) {
  const token = localStorage.getItem('session_token');
  const headers = new Headers(options?.headers);
  if (token) headers.set('Authorization', `Bearer ${token}`);
  const response = await fetch(`${API_URL}${path}`, { ...options, headers });

  if (!response.ok) {
    throw new Error((await response.text()) || 'Permintaan gagal diproses.');
  }

  return response;
}

const jsonOptions = (body: unknown, method = 'POST'): RequestInit => ({
  method,
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
});

const emptyLog: LogForm = {
  activity: '',
  date: '',
  start_time: '',
  end_time: '',
  result: '',
  pic: '',
};

const emptySummary: SummaryForm = {
  achievement: '',
  problems: '',
  next_plan: '',
};

function getStoredUser() {
  try {
    if (!localStorage.getItem('session_token')) {
      localStorage.removeItem('user');
      return null;
    }
    const value = JSON.parse(localStorage.getItem('user') ?? 'null') as User | null;
    return value?.id ? value : null;
  } catch {
    localStorage.removeItem('user');
    return null;
  }
}

function getWeeks(startValue: string, endValue: string) {
  if (!startValue || !endValue) return [];

  const start = new Date(`${startValue}T00:00:00`);
  const end = new Date(`${endValue}T00:00:00`);
  const monday = new Date(start);
  const day = monday.getDay();

  monday.setDate(monday.getDate() - (day === 0 ? 6 : day - 1));

  const weeks: { number: number; start: string; end: string }[] = [];

  for (
    let cursor = new Date(monday), number = 1;
    cursor <= end;
    number++, cursor.setDate(cursor.getDate() + 7)
  ) {
    const weekEnd = new Date(cursor);
    weekEnd.setDate(weekEnd.getDate() + 4);
    const rangeStart = cursor < start ? start : cursor;
    const rangeEnd = weekEnd > end ? end : weekEnd;

    weeks.push({
      number,
      start: toDateInputValue(rangeStart),
      end: toDateInputValue(rangeEnd),
    });
  }

  return weeks;
}

function toDateInputValue(date: Date) {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function formatDate(value: string) {
  if (!value) return '-';

  return new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'medium',
  }).format(new Date(`${value}T00:00:00`));
}

export default function Home() {
  const [isLogin, setIsLogin] = useState(true);
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [user, setUser] = useState<User | null>(null);
  const [profile, setProfile] = useState<User | null>(null);
  const [loadedAccountId, setLoadedAccountId] = useState(0);
  const [periods, setPeriods] = useState<Period[]>([]);
  const [selectedPeriodId, setSelectedPeriodId] = useState(0);
  const [logs, setLogs] = useState<Log[]>([]);
  const [summaries, setSummaries] = useState<Summary[]>([]);
  const [advisors, setAdvisors] = useState<Staff[]>([]);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [finalReview, setFinalReview] = useState<FinalReview>(null);
  const [logForm, setLogForm] = useState<LogForm>(emptyLog);
  const [summaryForm, setSummaryForm] = useState<SummaryForm>(emptySummary);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [selectedWeek, setSelectedWeek] = useState(1);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const [loading, setLoading] = useState(false);
  const [selectedProgram, setSelectedProgram] = useState('');
  const [isCreatingPeriod, setIsCreatingPeriod] = useState(false);

  const weeks = useMemo(
    () =>
      getWeeks(
        periods.find((period) => period.id === selectedPeriodId)?.period_start ?? '',
        periods.find((period) => period.id === selectedPeriodId)?.period_end ?? '',
      ),
    [periods, selectedPeriodId],
  );
  const selectedPeriod = periods.find((period) => period.id === selectedPeriodId);
  const latestPeriod = periods[0];
  const selectedWeekData = weeks.find((week) => week.number === selectedWeek);
  const weekLogs = selectedWeekData
    ? logs.filter(
        (item) =>
          item.date >= selectedWeekData.start &&
          item.date <= selectedWeekData.end,
      )
    : [];
  const isConfigured = Boolean(profile?.nim && selectedPeriod);
  const canCreatePeriod = Boolean(
    latestPeriod &&
      latestPeriod.period_end < toDateInputValue(new Date()),
  );

  useEffect(() => {
    const timeout = window.setTimeout(() => setUser(getStoredUser()), 0);
    return () => window.clearTimeout(timeout);
  }, []);

  useEffect(() => {
    if (!user || user.role !== 'mahasiswa') return;

    const timeout = window.setTimeout(() => {
      void Promise.all([
        api(`/api/profile?user_id=${user.id}`).then(
          (response) => response.json() as Promise<User>,
        ),
        api(`/api/periods?user_id=${user.id}`).then(
          (response) => response.json() as Promise<Period[]>,
        ),
        api('/api/staff?role=dosen').then(
          (response) => response.json() as Promise<Staff[]>,
        ),
      ])
        .then(([userProfile, userPeriods, dosen]) => {
          setProfile(userProfile);
          setPeriods(userPeriods);
          setAdvisors(dosen);
          const today = toDateInputValue(new Date());
          const currentPeriod = userPeriods.find(
            (period) =>
              period.period_start <= today && period.period_end >= today,
          );
          setSelectedPeriodId((currentPeriod ?? userPeriods[0])?.id ?? 0);
          setLoadedAccountId(user.id);
        })
        .catch((reason: unknown) => {
          setError(
            reason instanceof Error ? reason.message : 'Data gagal dimuat.',
          );
          setLoadedAccountId(user.id);
        });
    }, 0);

    return () => window.clearTimeout(timeout);
  }, [user]);

  useEffect(() => {
    if (!user || !selectedPeriodId) return;

    let cancelled = false;
    const timeout = window.setTimeout(() => {
      void       Promise.all([
        api(`/api/logs?user_id=${user.id}&period_id=${selectedPeriodId}`).then(
          (response) => response.json() as Promise<Log[]>,
        ),
        api(
          `/api/weekly-summary?user_id=${user.id}&period_id=${selectedPeriodId}`,
        ).then((response) => response.json() as Promise<Summary[]>),
        api(`/api/reviews?student_id=${user.id}&period_id=${selectedPeriodId}`).then(
          (response) => response.json() as Promise<Review[]>,
        ),
        api(`/api/final-review?student_id=${user.id}&period_id=${selectedPeriodId}`).then(
          (response) => response.json() as Promise<FinalReview>,
        ),
      ])
        .then(([periodLogs, periodSummaries, periodReviews, periodFinalReview]) => {
          if (cancelled) return;
          setLogs(periodLogs);
          setSummaries(periodSummaries);
          setReviews(periodReviews);
          setFinalReview(periodFinalReview);
          const selectedSummary = periodSummaries.find(
            (item) => item.week_number === selectedWeek,
          );
          setSummaryForm(
            selectedSummary
              ? {
                  achievement: selectedSummary.achievement,
                  problems: selectedSummary.problems,
                  next_plan: selectedSummary.next_plan,
                }
              : emptySummary,
          );
        })
        .catch((reason: unknown) => {
          if (!cancelled) {
            setError(
              reason instanceof Error ? reason.message : 'Data gagal dimuat.',
            );
          }
        });
    }, 0);

    return () => {
      cancelled = true;
      window.clearTimeout(timeout);
    };
  }, [selectedPeriodId, selectedWeek, periods, user]);

  const submitAuth = async (event: FormEvent) => {
    event.preventDefault();
    setError('');
    setMessage('');
    setLoading(true);

    try {
      const response = await api(
        `/api/${isLogin ? 'login' : 'register'}`,
        jsonOptions({
          username: username.trim(),
          password,
          role: 'mahasiswa',
        }),
      );

      if (isLogin) {
        const data = (await response.json()) as { user: User; token: string };
        setUser(data.user);
        localStorage.setItem('user', JSON.stringify(data.user));
        localStorage.setItem('session_token', data.token);
        setPassword('');
      } else {
        setIsLogin(true);
        setPassword('');
        setMessage('Pendaftaran berhasil. Silakan login.');
      }
    } catch (reason) {
      setError(
        reason instanceof Error
          ? reason.message
          : 'Server tidak dapat dihubungi.',
      );
    } finally {
      setLoading(false);
    }
  };

  const profileForm: ProfileForm = {
    nim: profile?.nim ?? '',
    role: 'mahasiswa',
    program_type: profile?.program_type ?? '',
    period_start: profile?.period_start ?? '',
    period_end: profile?.period_end ?? '',
    advisor_id: profile?.advisor_id ?? 0,
    company_name: profile?.company_name ?? '',
    pic_name: profile?.pic_name ?? '',
  };

  const updateProfile = (key: keyof ProfileForm, value: string | number) => {
    setProfile(
      (current) =>
        ({
          ...(current ?? {
            id: user?.id ?? 0,
            username: user?.username ?? '',
          }),
          [key]: value,
        }) as User,
    );
  };

  const submitProfile = async (event: FormEvent) => {
    event.preventDefault();
    if (!user) return;

    setError('');
    setLoading(true);

    try {
      if (isCreatingPeriod) {
        const response = await api(
          `/api/periods?user_id=${user.id}`,
          jsonOptions({
            program_type: profileForm.program_type,
            period_start: profileForm.period_start,
            period_end: profileForm.period_end,
            advisor_id: profileForm.advisor_id,
            company_name: profileForm.company_name,
            pic_name: profileForm.pic_name,
          }),
        );
        const newPeriod = (await response.json()) as Period;
        const updatedPeriods = await (
          await api(`/api/periods?user_id=${user.id}`)
        ).json() as Period[];

        setPeriods(updatedPeriods);
        setSelectedPeriodId(newPeriod.id);
        setSelectedWeek(1);
        setSelectedProgram('');
        setIsCreatingPeriod(false);
        setMessage('Periode baru berhasil disimpan.');
        return;
      }

      const response = await api(
        `/api/profile?user_id=${user.id}`,
        jsonOptions({ ...profileForm, role: 'mahasiswa' }, 'PUT'),
      );

      setProfile(await response.json());
      const savedPeriods = await (
        await api(`/api/periods?user_id=${user.id}`)
      ).json() as Period[];
      setPeriods(savedPeriods);
      setSelectedPeriodId(savedPeriods[0]?.id ?? 0);
      setMessage('Profil dan periode berhasil disimpan.');
      setSelectedWeek(1);
    } catch (reason) {
      setError(
        reason instanceof Error ? reason.message : 'Profil gagal disimpan.',
      );
    } finally {
      setLoading(false);
    }
  };

  const deleteSelectedPeriod = async () => {
    if (!user || !selectedPeriod) return;
    const periodName = selectedPeriod.program_type === 'magang'
      ? 'Magang'
      : 'Kerja Praktik';
    const confirmed = window.confirm(
      `Hapus periode ${periodName} (${formatDate(selectedPeriod.period_start)} – ${formatDate(selectedPeriod.period_end)}) beserta semua log, kesimpulan, dan nilainya? Akun mahasiswa tetap disimpan. Tindakan ini tidak dapat dibatalkan.`,
    );
    if (!confirmed) return;

    setError('');
    setMessage('');
    setLoading(true);
    try {
      await api(
        `/api/periods?user_id=${user.id}&period_id=${selectedPeriod.id}`,
        { method: 'DELETE' },
      );
      setPeriods((current) => current.filter((period) => period.id !== selectedPeriod.id));
      setSelectedPeriodId(0);
      setSelectedWeek(1);
      setLogs([]);
      setSummaries([]);
      setReviews([]);
      setFinalReview(null);
      setSummaryForm(emptySummary);
      setLogForm(emptyLog);
      setEditingId(null);
      setSelectedProgram('');
      setIsCreatingPeriod(false);
      setProfile((current) => current
        ? {
            ...current,
            program_type: '',
            period_start: '',
            period_end: '',
            advisor_id: 0,
            company_name: '',
            pic_name: '',
          }
        : current);
      setMessage('Periode dan seluruh isinya berhasil dihapus. Silakan buat periode baru.');
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Periode gagal dihapus.');
    } finally {
      setLoading(false);
    }
  };

  const submitLog = async (event: FormEvent) => {
    event.preventDefault();
    if (!user) return;

    setError('');
    setLoading(true);

    try {
      await api(
        editingId ? `/api/logs?id=${editingId}` : '/api/logs',
        jsonOptions(
          {
            ...logForm,
            user_id: user.id,
            period_id: selectedPeriodId,
          },
          editingId ? 'PUT' : 'POST',
        ),
      );

      setLogForm(emptyLog);
      setEditingId(null);
      const response = await api(
        `/api/logs?user_id=${user.id}&period_id=${selectedPeriodId}`,
      );
      setLogs((await response.json()) as Log[]);
      setReviews((await (await api(`/api/reviews?student_id=${user.id}&period_id=${selectedPeriodId}`)).json()) as Review[]);
      setMessage('Aktivitas berhasil disimpan.');
    } catch (reason) {
      setError(
        reason instanceof Error
          ? reason.message
          : 'Aktivitas gagal disimpan.',
      );
    } finally {
      setLoading(false);
    }
  };

  const deleteLog = async (id: number) => {
    if (!user || !window.confirm('Hapus aktivitas ini?')) return;

    try {
      await api(`/api/logs?id=${id}`, { method: 'DELETE' });
      setLogs((items) => items.filter((item) => item.id !== id));
      if (user && selectedPeriodId) {
        setReviews((await (await api(`/api/reviews?student_id=${user.id}&period_id=${selectedPeriodId}`)).json()) as Review[]);
      }
    } catch (reason) {
      setError(
        reason instanceof Error ? reason.message : 'Aktivitas gagal dihapus.',
      );
    }
  };

  const submitSummary = async (event: FormEvent) => {
    event.preventDefault();
    if (!user) return;

    setError('');
    setLoading(true);

    try {
      await api(
        `/api/weekly-summary?user_id=${user.id}`,
        jsonOptions({
          ...summaryForm,
          user_id: user.id,
          period_id: selectedPeriodId,
          week_number: selectedWeek,
        }),
      );

      const [savedSummaries, savedReviews] = await Promise.all([
        api(`/api/weekly-summary?user_id=${user.id}&period_id=${selectedPeriodId}`).then((response) => response.json() as Promise<Summary[]>),
        api(`/api/reviews?student_id=${user.id}&period_id=${selectedPeriodId}`).then((response) => response.json() as Promise<Review[]>),
      ]);
      setSummaries(savedSummaries);
      setReviews(savedReviews);
      setMessage('Kesimpulan mingguan berhasil disimpan.');
    } catch (reason) {
      setError(
        reason instanceof Error
          ? reason.message
          : 'Kesimpulan gagal disimpan.',
      );
    } finally {
      setLoading(false);
    }
  };

  const chooseWeek = (number: number) => {
    setSelectedWeek(number);
    const saved = summaries.find((item) => item.week_number === number);

    setSummaryForm(
      saved
        ? {
            achievement: saved.achievement,
            problems: saved.problems,
            next_plan: saved.next_plan,
          }
        : emptySummary,
    );
  };

  const exportStudentPDF = (weekNumber?: number) => {
    if (!selectedPeriod || !profile) return;
    const reportLogs = weekNumber && selectedWeekData
      ? logs.filter(
          (item) =>
            item.date >= selectedWeekData.start &&
            item.date <= selectedWeekData.end,
        )
      : logs;
    const reportSummaries = weekNumber
      ? summaries.filter((item) => item.week_number === weekNumber)
      : summaries;
    const reportWeekNumbers = new Set<number>([
      ...reportSummaries.map((item) => item.week_number),
      ...reviews.filter((item) => !weekNumber || item.week_number === weekNumber).map((item) => item.week_number),
      ...reportLogs.flatMap((item) => {
        const week = weeks.find((periodWeek) => item.date >= periodWeek.start && item.date <= periodWeek.end);
        return week ? [week.number] : [];
      }),
    ]);
    const activityRows = reportLogs.map((item) => `<tr>
      <td>${escapeHTML(formatDate(item.date))}</td>
      <td>${escapeHTML(`${item.start_time}–${item.end_time}`)}</td>
      <td>${escapeHTML(item.pic)}</td>
      <td>${escapeHTML(item.activity)}</td>
      <td>${escapeHTML(item.result)}</td>
    </tr>`).join('');
    const weeklySections = [...reportWeekNumbers].sort((a, b) => a - b).map((number) => {
      const summary = reportSummaries.find((item) => item.week_number === number);
      const review = reviews.find((item) => item.week_number === number);
      return `<section><h2>Minggu ${number}</h2>
        <p><b>Pencapaian:</b> ${escapeHTML(summary?.achievement || 'Belum diisi')}</p>
        <p><b>Masalah:</b> ${escapeHTML(summary?.problems || '-')}</p>
        <p><b>Rencana minggu depan:</b> ${escapeHTML(summary?.next_plan || 'Belum diisi')}</p>
        <p><b>Perusahaan:</b> ${escapeHTML(selectedPeriod.company_name || '-')} · <b>PIC lapangan:</b> ${escapeHTML(selectedPeriod.pic_name || '-')}</p>
        <p><b>Nilai dosen:</b> ${review ? review.grade : 'Belum dinilai'}</p>
        <p><b>Feedback:</b> ${escapeHTML(review?.feedback || '-')}</p></section>`;
    }).join('');
    const content = `<p><b>Mahasiswa:</b> ${escapeHTML(user?.username ?? '')} (${escapeHTML(profile.nim)})<br>
      <b>Kegiatan:</b> ${selectedPeriod.program_type === 'magang' ? 'Magang' : 'Kerja Praktik'}<br>
      <b>Periode:</b> ${formatDate(selectedPeriod.period_start)} – ${formatDate(selectedPeriod.period_end)}<br>
      <b>Dosen Pembimbing:</b> ${escapeHTML(selectedPeriod.advisor_name || '-')} · <b>PIC:</b> ${escapeHTML(selectedPeriod.pic_name || '-')}</p>
      <h2>Aktivitas harian${weekNumber ? ` · Minggu ${weekNumber}` : ''}</h2>
      <table><thead><tr><th>Tanggal</th><th>Waktu</th><th>PIC</th><th>Aktivitas</th><th>Hasil</th></tr></thead>
      <tbody>${activityRows || '<tr><td colspan="5">Tidak ada aktivitas.</td></tr>'}</tbody></table>
      ${weeklySections || '<p>Belum ada kesimpulan mingguan.</p>'}
      <h2>Nilai akhir sesi</h2><p><b>Nilai:</b> ${finalReview ? finalReview.grade : 'Belum dinilai'}<br>
      <b>Komentar:</b> ${escapeHTML(finalReview?.comment || '-')}</p>`;
    try {
      openPrintableReport(
        `Rekap Log Magang - ${profile.nim}${weekNumber ? ` - Minggu ${weekNumber}` : ''}`,
        content,
      );
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'PDF gagal dibuka.');
    }
  };

  const logout = async () => {
    let logoutError = '';
    if (localStorage.getItem('session_token')) {
      try {
        await api('/api/logout', { method: 'POST' });
      } catch (reason) {
        logoutError = reason instanceof Error ? reason.message : 'Sesi gagal diakhiri di server.';
      }
    }
    localStorage.removeItem('user');
    localStorage.removeItem('session_token');
    setUser(null);
    setProfile(null);
    setPeriods([]);
    setSelectedPeriodId(0);
    setLogs([]);
    setSummaries([]);
    setReviews([]);
    setFinalReview(null);
    setLoadedAccountId(0);
    setError(logoutError);
  };

  if (!user) {
    return (
      <main className="auth-shell">
        <section className="auth-card">
          <div className="brand-mark">LM</div>
          <p className="eyebrow">LOG MAGANG MAHASISWA</p>
          <h1>{isLogin ? 'Selamat datang kembali' : 'Buat akun baru'}</h1>
          <p className="subtitle">
            {isLogin
              ? 'Masuk untuk mengelola jurnal mingguanmu.'
              : 'Buat akun mahasiswa untuk mulai mencatat kegiatan magang.'}
          </p>

          {(error || message) && (
            <div className={error ? 'notice' : 'success'}>
              {error || message}
            </div>
          )}

          <form onSubmit={submitAuth} className="form-stack">
            <label htmlFor="username">Username</label>
            <input
              id="username"
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              required
            />

            <label htmlFor="password">Password</label>
            <input
              id="password"
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              required
            />

            <button className="primary-button" disabled={loading}>
              {loading ? 'Memproses...' : isLogin ? 'Masuk' : 'Daftar'}
            </button>
          </form>

          <p className="switch-auth">
            {isLogin ? 'Belum punya akun?' : 'Sudah punya akun?'}{' '}
            <button
              type="button"
              onClick={() => {
                setIsLogin(!isLogin);
                setError('');
                setMessage('');
              }}
            >
              {isLogin ? 'Daftar di sini' : 'Login di sini'}
            </button>
          </p>
          {isLogin && <p className="demo-accounts">Akun demo dosen: grace / nata / lia — `dosen123` · Koordinator: `koordinator` / `koordinator123`</p>}
        </section>
      </main>
    );
  }

  if (user.role !== 'mahasiswa') {
    return <RoleDashboard user={user} onLogout={logout} />;
  }

  if (loadedAccountId !== user.id) {
    return (
      <main className="dashboard-shell">
        <p className="empty-state">Memuat periode kegiatan...</p>
      </main>
    );
  }

  if (!isConfigured || isCreatingPeriod) {
    return (
      <main className="dashboard-shell">
        <header className="topbar">
          <div className="brand">
            <span className="brand-mark small">LM</span>
            Log Magang
          </div>
          <button className="logout-button" onClick={logout}>
            Keluar
          </button>
        </header>

        <section className="setup-card">
          <p className="eyebrow">
            {isCreatingPeriod ? 'PERIODE BARU' : 'LANGKAH 1 DARI 2'}
          </p>
          <h1>
            {isCreatingPeriod ? 'Pilih kegiatan berikutnya' : 'Pilih jenis kegiatan'}
          </h1>
          <p className="subtitle">
            {isCreatingPeriod
              ? 'Riwayat periode sebelumnya tetap tersimpan dan tidak akan tercampur.'
              : 'Pilih program yang akan kamu gunakan untuk mengisi jurnal mahasiswa.'}
          </p>

          {error && <div className="notice">{error}</div>}

          {!selectedProgram ? (
            <div className="program-choice">
              <button
                type="button"
                className="program-card"
                onClick={() => {
                  setSelectedProgram('magang');
                  updateProfile('program_type', 'magang');
                }}
              >
                <span className="program-icon">🎒</span>
                <strong>Magang</strong>
                <span>Pengalaman kerja di perusahaan atau instansi.</span>
              </button>

              <button
                type="button"
                className="program-card"
                onClick={() => {
                  setSelectedProgram('kerja_praktik');
                  updateProfile('program_type', 'kerja_praktik');
                }}
              >
                <span className="program-icon">📚</span>
                <strong>Kerja Praktik</strong>
                <span>Penerapan ilmu dalam kegiatan kerja praktik.</span>
              </button>
            </div>
          ) : (
            <>
              <p className="selected-program">
                Dipilih:{' '}
                <strong>
                  {selectedProgram === 'magang' ? 'Magang' : 'Kerja Praktik'}
                </strong>
              </p>

              <form onSubmit={submitProfile} className="form-stack">
                {!isCreatingPeriod && (
                  <>
                    <label>NIM</label>
                    <input
                      value={profileForm.nim}
                      onChange={(event) =>
                        updateProfile('nim', event.target.value)
                      }
                      placeholder="12S24032"
                      required
                    />

                    <label>Peran</label>
                    <select value="mahasiswa" disabled>
                      <option value="mahasiswa">Mahasiswa</option>
                    </select>
                  </>
                )}

                <label htmlFor="advisor-select">Pilih Dosen Pembimbing</label>
                <select
                  id="advisor-select"
                  value={profileForm.advisor_id || ''}
                  onChange={(event) =>
                    updateProfile('advisor_id', Number(event.target.value))
                  }
                  required
                >
                  <option value="">Pilih dosen pembimbing</option>
                  {advisors.map((advisor) => (
                    <option key={advisor.id} value={advisor.id}>
                      {advisor.display_name}
                    </option>
                  ))}
                </select>

                <label htmlFor="company-name">Nama perusahaan / instansi</label>
                <input
                  id="company-name"
                  value={profileForm.company_name}
                  onChange={(event) => updateProfile('company_name', event.target.value)}
                  placeholder="Nama perusahaan atau instansi"
                  required
                />

                <label htmlFor="pic-confirmation">Nama PIC / Pembimbing Lapangan</label>
                <input
                  id="pic-confirmation"
                  value={profileForm.pic_name}
                  onChange={(event) => updateProfile('pic_name', event.target.value)}
                  placeholder="Nama PIC di perusahaan"
                  required
                />

                <div className="date-grid">
                  <div>
                    <label>Mulai periode</label>
                    <input
                      type="date"
                      value={profileForm.period_start}
                      onChange={(event) =>
                        updateProfile('period_start', event.target.value)
                      }
                      required
                    />
                  </div>

                  <div>
                    <label>Selesai periode</label>
                    <input
                      type="date"
                      value={profileForm.period_end}
                      onChange={(event) =>
                        updateProfile('period_end', event.target.value)
                      }
                      required
                    />
                  </div>
                </div>

                <div className="button-row">
                  <button
                    type="button"
                    className="secondary-button"
                    onClick={() => {
                      setSelectedProgram('');
                      if (isCreatingPeriod) {
                        setIsCreatingPeriod(false);
                      }
                    }}
                  >
                    {isCreatingPeriod ? 'Batal' : 'Ganti pilihan'}
                  </button>
                  <button className="primary-button" disabled={loading}>
                    {loading
                      ? 'Menyimpan...'
                      : isCreatingPeriod
                        ? 'Simpan periode baru'
                        : 'Mulai jurnal saya'}
                  </button>
                </div>
              </form>
            </>
          )}
        </section>
      </main>
    );
  }

  const currentSummary = summaries.find(
    (item) => item.week_number === selectedWeek,
  );
  const currentReview = reviews.find(
    (item) => item.week_number === selectedWeek,
  );

  return (
    <main className="dashboard-shell">
      <header className="topbar">
        <div className="brand">
          <span className="brand-mark small">LM</span>
          Log Magang
        </div>

        <div className="header-actions">
          <span className="user-label">
            {profile?.nim} ·{' '}
            {selectedPeriod?.program_type === 'magang'
              ? 'Magang'
              : 'Kerja Praktik'}
          </span>
          {periods.length > 1 && (
            <select
              className="period-select"
              aria-label="Pilih periode kegiatan"
              value={selectedPeriodId}
              onChange={(event) => {
                setSelectedPeriodId(Number(event.target.value));
                setSelectedWeek(1);
                setLogs([]);
                setSummaries([]);
                setSummaryForm(emptySummary);
                setEditingId(null);
                setLogForm(emptyLog);
              }}
            >
              {periods.map((period) => (
                <option key={period.id} value={period.id}>
                  {period.program_type === 'magang' ? 'Magang' : 'Kerja Praktik'}{' '}
                  · {formatDate(period.period_start)} – {formatDate(period.period_end)}
                </option>
              ))}
            </select>
          )}
          {canCreatePeriod && (
            <button
              className="secondary-button"
              onClick={() => {
                setError('');
                setMessage('');
                setSelectedProgram('');
                setProfile((current) =>
                  current
                    ? {
                        ...current,
                        program_type: '',
                        period_start: '',
                        period_end: '',
                        advisor_id: 0,
                        company_name: '',
                        pic_name: '',
                      }
                    : current,
                );
                setIsCreatingPeriod(true);
              }}
            >
              Periode baru
            </button>
          )}
          <button
            className="secondary-button"
            onClick={() => exportStudentPDF()}
          >
            Ekspor seluruh periode PDF
          </button>
          {selectedPeriod && (
            <button
              className="period-delete-button"
              onClick={() => void deleteSelectedPeriod()}
              disabled={loading}
            >
              Hapus periode ini
            </button>
          )}
          <button className="logout-button" onClick={logout}>
            Keluar
          </button>
        </div>
      </header>

      <section className="dashboard-content">
        <div className="welcome">
          <div>
            <p className="eyebrow">JURNAL MINGGUAN MAHASISWA</p>
            <h1>Halo, {user.username} 👋</h1>
            <p className="subtitle">
              {formatDate(selectedPeriod?.period_start ?? '')} –{' '}
              {formatDate(selectedPeriod?.period_end ?? '')}
            </p>
          </div>
        </div>

        {(error || message) && (
          <div className={error ? 'notice' : 'success'}>
            {error || message}
          </div>
        )}

        <div className="week-tabs">
          {weeks.map((week) => (
            <button
              className={
                selectedWeek === week.number
                  ? 'week-tab active'
                  : 'week-tab'
              }
              onClick={() => chooseWeek(week.number)}
              key={week.number}
            >
              Minggu {week.number}
              <small>{formatDate(week.start)}</small>
            </button>
          ))}
        </div>

        {currentReview && (
          <section className="review-result">
            <div className="review-result-heading">
              <h2>Penilaian minggu {selectedWeek}</h2>
              {Date.parse(currentReview.student_updated_at) > Date.parse(currentReview.reviewed_at) && (
                <span className="revision-badge">Diperbarui setelah dinilai</span>
              )}
            </div>
            <p className="grade-value">Nilai {currentReview.grade}</p>
            <p><b>Feedback dosen:</b> {currentReview.feedback || 'Tidak ada catatan.'}</p>
            {currentReview.student_updated_at && (
              <p className="muted-text">Terakhir diperbarui {new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(currentReview.student_updated_at))}</p>
            )}
          </section>
        )}
        {finalReview && (
          <section className="review-result final-grade-student">
            <div className="review-result-heading"><h2>Nilai akhir sesi</h2><strong>{finalReview.grade}</strong></div>
            <p>{finalReview.comment || 'Tidak ada komentar penutup.'}</p>
          </section>
        )}
        <p className="verification-status">
          Perusahaan: {selectedPeriod?.company_name || '-'} · PIC lapangan: {selectedPeriod?.pic_name || '-'}
        </p>

        <section className="log-composer">
          <div className="section-heading">
            <div>
              <h2>{editingId ? 'Edit aktivitas' : 'Aktivitas harian'}</h2>
              <p>
                {selectedWeekData
                  ? `${formatDate(selectedWeekData.start)} – ${formatDate(selectedWeekData.end)} · Senin–Jumat`
                  : 'Pilih minggu jurnal.'}
              </p>
            </div>
            <button
              type="button"
              className="secondary-button"
              onClick={() => exportStudentPDF(selectedWeek)}
            >
              Ekspor minggu {selectedWeek} PDF
            </button>
          </div>

          <form onSubmit={submitLog} className="form-stack">
            <div className="date-grid">
              <div>
                <label>Tanggal</label>
                <input
                  type="date"
                  value={logForm.date}
                  min={selectedWeekData?.start}
                  max={selectedWeekData?.end}
                  onChange={(event) =>
                    setLogForm({ ...logForm, date: event.target.value })
                  }
                  required
                />
              </div>

              <div>
                <label>PIC / Pembimbing</label>
                <input
                  value={logForm.pic}
                  onChange={(event) =>
                    setLogForm({ ...logForm, pic: event.target.value })
                  }
                  placeholder="Nama PIC"
                  required
                />
              </div>
            </div>

            <div className="date-grid">
              <div>
                <label>Mulai</label>
                <input
                  type="time"
                  value={logForm.start_time}
                  onChange={(event) =>
                    setLogForm({ ...logForm, start_time: event.target.value })
                  }
                  required
                />
              </div>

              <div>
                <label>Selesai</label>
                <input
                  type="time"
                  value={logForm.end_time}
                  onChange={(event) =>
                    setLogForm({ ...logForm, end_time: event.target.value })
                  }
                  required
                />
              </div>
            </div>

            <label>Aktivitas</label>
            <textarea
              value={logForm.activity}
              onChange={(event) =>
                setLogForm({ ...logForm, activity: event.target.value })
              }
              placeholder="Jelaskan kegiatan yang dikerjakan..."
              required
            />

            <label>Hasil pengerjaan</label>
            <textarea
              value={logForm.result}
              onChange={(event) =>
                setLogForm({ ...logForm, result: event.target.value })
              }
              placeholder="Tuliskan hasil atau output..."
              required
            />

            <div className="button-row">
              <button className="primary-button" disabled={loading}>
                {editingId ? 'Simpan perubahan' : 'Tambah aktivitas'}
              </button>

              {editingId && (
                <button
                  type="button"
                  className="secondary-button"
                  onClick={() => {
                    setEditingId(null);
                    setLogForm(emptyLog);
                  }}
                >
                  Batal
                </button>
              )}
            </div>
          </form>
        </section>

        <section className="history">
          <div className="section-heading">
            <div>
              <h2>Aktivitas minggu {selectedWeek}</h2>
              <p>{weekLogs.length} catatan pada minggu ini.</p>
            </div>
          </div>

          <ul className="log-list">
            {weekLogs.length === 0 ? (
              <li className="empty-state">
                Belum ada aktivitas pada minggu ini.
              </li>
            ) : (
              weekLogs.map((item) => (
                <li className="log-item" key={item.id}>
                  <div className="log-icon">✓</div>

                  <div className="log-body">
                    <strong>{item.activity}</strong>
                    <p>
                      {formatDate(item.date)} · {item.start_time}–
                      {item.end_time} · PIC: {item.pic}
                    </p>
                    <p className="result">{item.result}</p>
                  </div>

                  <div className="item-actions">
                    <button
                      onClick={() => {
                        setEditingId(item.id);
                        setLogForm({
                          activity: item.activity,
                          date: item.date,
                          start_time: item.start_time,
                          end_time: item.end_time,
                          result: item.result,
                          pic: item.pic,
                        });
                      }}
                    >
                      Edit
                    </button>
                    <button onClick={() => void deleteLog(item.id)}>
                      Hapus
                    </button>
                  </div>
                </li>
              ))
            )}
          </ul>
        </section>

        <section className="log-composer summary-card">
          <div className="section-heading">
            <div>
              <h2>Kesimpulan minggu {selectedWeek}</h2>
              <p>
                Bisa diisi atau diperbarui kapan saja, termasuk untuk minggu
                yang terlewat.
              </p>
            </div>
            {currentSummary && (
              <span className="count-badge">Tersimpan</span>
            )}
          </div>

          <form onSubmit={submitSummary} className="form-stack">
            <label>Pencapaian minggu ini</label>
            <textarea
              value={summaryForm.achievement}
              onChange={(event) =>
                setSummaryForm({
                  ...summaryForm,
                  achievement: event.target.value,
                })
              }
              required
            />

            <label>Persoalan atau masalah yang dihadapi</label>
            <textarea
              value={summaryForm.problems}
              onChange={(event) =>
                setSummaryForm({
                  ...summaryForm,
                  problems: event.target.value,
                })
              }
            />

            <label>Rencana minggu depan</label>
            <textarea
              value={summaryForm.next_plan}
              onChange={(event) =>
                setSummaryForm({
                  ...summaryForm,
                  next_plan: event.target.value,
                })
              }
              required
            />

            <button className="primary-button" disabled={loading}>
              Simpan kesimpulan minggu {selectedWeek}
            </button>
          </form>
        </section>
      </section>
    </main>
  );
}
