'use client';

import { FormEvent, useEffect, useMemo, useState } from 'react';
import { escapeHTML, openPrintableReport } from './print-report';

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

type User = { id: number; username: string; display_name: string; role: string };
type Staff = { id: number; display_name: string; username: string };
type Student = {
  student_id: number;
  username: string;
  display_name: string;
  nim: string;
  period_id: number;
  program_type: string;
  period_start: string;
  period_end: string;
  advisor_id: number;
  advisor_name: string;
  company_name: string;
  pic_name: string;
  log_count: number;
  summary_count: number;
  review_count: number;
  current_week_logs: number;
  final_grade: number | null;
};
type Log = {
  id: number;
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
  week_number: number;
  achievement: string;
  problems: string;
  next_plan: string;
  updated_at: string;
};
type Review = {
  id: number;
  week_number: number;
  grade: number;
  feedback: string;
  reviewed_at: string;
  student_updated_at: string;
};
type FinalReview = {
  grade: number;
  comment: string;
  reviewed_at: string;
} | null;

async function api(path: string, options?: RequestInit) {
  const headers = new Headers(options?.headers);
  const token = localStorage.getItem('session_token');
  if (token) headers.set('Authorization', `Bearer ${token}`);
  const response = await fetch(`${API_URL}${path}`, { ...options, headers });
  if (!response.ok) {
    throw new Error((await response.text()) || 'Permintaan gagal diproses.');
  }
  return response;
}

function jsonOptions(body: unknown, method = 'POST'): RequestInit {
  return {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  };
}

function dateLabel(value: string) {
  if (!value) return '-';
  return new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium' }).format(
    new Date(`${value}T00:00:00`),
  );
}

function getWeeks(startValue: string, endValue: string) {
  if (!startValue || !endValue) return [];
  const start = new Date(`${startValue}T00:00:00`);
  const end = new Date(`${endValue}T00:00:00`);
  const monday = new Date(start);
  monday.setDate(monday.getDate() - ((monday.getDay() + 6) % 7));
  const weeks: { number: number; start: string; end: string }[] = [];

  for (let cursor = new Date(monday), number = 1; cursor <= end; number++, cursor.setDate(cursor.getDate() + 7)) {
    const weekEnd = new Date(cursor);
    weekEnd.setDate(weekEnd.getDate() + 4);
    const rangeStart = cursor < start ? start : cursor;
    const rangeEnd = weekEnd > end ? end : weekEnd;
    weeks.push({
      number,
      start: dateInputValue(rangeStart),
      end: dateInputValue(rangeEnd),
    });
  }
  return weeks;
}

function displayProgram(value: string) {
  return value === 'magang' ? 'Magang' : 'Kerja Praktik';
}

function dateInputValue(value: Date) {
  const year = value.getFullYear();
  const month = String(value.getMonth() + 1).padStart(2, '0');
  const day = String(value.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function formatTimestamp(value: string) {
  if (!value) return '-';
  return new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(new Date(value));
}

function makeReportContent(
  student: Student,
  logs: Log[],
  summaries: Summary[],
  reviews: Review[],
  finalReview: FinalReview,
  weekNumber?: number,
) {
  const selectedLogs = weekNumber
    ? logs.filter((log) => {
        const week = getWeeks(student.period_start, student.period_end).find(
          (item) => item.number === weekNumber,
        );
        return Boolean(week && log.date >= week.start && log.date <= week.end);
      })
    : logs;
  const selectedSummaries = weekNumber
    ? summaries.filter((item) => item.week_number === weekNumber)
    : summaries;
  const weekNumbers = new Set<number>([
    ...selectedSummaries.map((item) => item.week_number),
    ...reviews.filter((item) => !weekNumber || item.week_number === weekNumber).map((item) => item.week_number),
    ...selectedLogs.flatMap((log) => {
      const week = getWeeks(student.period_start, student.period_end).find(
        (item) => log.date >= item.start && log.date <= item.end,
      );
      return week ? [week.number] : [];
    }),
  ]);
  const activities = selectedLogs.map((log) => `<tr>
    <td>${escapeHTML(dateLabel(log.date))}</td>
    <td>${escapeHTML(`${log.start_time}–${log.end_time}`)}</td>
    <td>${escapeHTML(log.pic)}</td>
    <td>${escapeHTML(log.activity)}</td>
    <td>${escapeHTML(log.result)}</td>
  </tr>`).join('');
  const weeklyRows = [...weekNumbers].sort((a, b) => a - b).map((number) => {
    const summary = selectedSummaries.find((item) => item.week_number === number);
    const review = reviews.find((item) => item.week_number === number);
    return `<section><h2>Minggu ${number}</h2>
      <p><b>Pencapaian:</b> ${escapeHTML(summary?.achievement || 'Belum diisi')}</p>
      <p><b>Masalah:</b> ${escapeHTML(summary?.problems || '-')}</p>
      <p><b>Rencana minggu depan:</b> ${escapeHTML(summary?.next_plan || 'Belum diisi')}</p>
      <p><b>Perusahaan:</b> ${escapeHTML(student.company_name || '-')} · <b>PIC lapangan:</b> ${escapeHTML(student.pic_name || '-')}</p>
      <p><b>Nilai dosen:</b> ${review ? review.grade : 'Belum dinilai'}</p>
      <p><b>Feedback:</b> ${escapeHTML(review?.feedback || '-')}</p></section>`;
  }).join('');

  return `<p><b>Mahasiswa:</b> ${escapeHTML(student.display_name)} (${escapeHTML(student.nim)})<br>
    <b>Kegiatan:</b> ${displayProgram(student.program_type)}<br>
    <b>Periode:</b> ${dateLabel(student.period_start)} – ${dateLabel(student.period_end)}<br>
    <b>Dosen:</b> ${escapeHTML(student.advisor_name || '-')} · <b>PIC:</b> ${escapeHTML(student.pic_name || '-')}</p>
    <h2>Aktivitas harian${weekNumber ? ` · Minggu ${weekNumber}` : ''}</h2>
    <table><thead><tr><th>Tanggal</th><th>Waktu</th><th>PIC</th><th>Aktivitas</th><th>Hasil</th></tr></thead>
      <tbody>${activities || '<tr><td colspan="5">Tidak ada aktivitas.</td></tr>'}</tbody></table>
    ${weeklyRows || '<p class="muted">Belum ada kesimpulan mingguan.</p>'}
    <h2>Nilai akhir</h2><p><b>Nilai:</b> ${finalReview ? finalReview.grade : 'Belum dinilai'}<br>
    <b>Komentar:</b> ${escapeHTML(finalReview?.comment || '-')}</p>`;
}

export default function RoleDashboard({
  user,
  onLogout,
}: {
  user: User;
  onLogout: () => void;
}) {
  const [students, setStudents] = useState<Student[]>([]);
  const [advisors, setAdvisors] = useState<Staff[]>([]);
  const [search, setSearch] = useState('');
  const [advisorFilter, setAdvisorFilter] = useState('');
  const [programFilter, setProgramFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [selectedKey, setSelectedKey] = useState('');
  const [logs, setLogs] = useState<Log[]>([]);
  const [summaries, setSummaries] = useState<Summary[]>([]);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [finalReview, setFinalReview] = useState<FinalReview>(null);
  const [selectedWeek, setSelectedWeek] = useState(1);
  const [grade, setGrade] = useState('');
  const [feedback, setFeedback] = useState('');
  const [finalGrade, setFinalGrade] = useState('');
  const [finalComment, setFinalComment] = useState('');
  const [mappingAdvisor, setMappingAdvisor] = useState('');
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const [loading, setLoading] = useState(true);

  const selectedStudent = students.find(
    (student) => `${student.student_id}-${student.period_id}` === selectedKey,
  );

  useEffect(() => {
    let active = true;
    void Promise.all([
      api(`/api/role-data?user_id=${user.id}`).then((response) => response.json() as Promise<Student[]>),
      api('/api/staff?role=dosen').then((response) => response.json() as Promise<Staff[]>),
    ]).then(([data, dosen]) => {
      if (!active) return;
      setStudents(data);
      setAdvisors(dosen);
      setSelectedKey((current) => current || (data[0] ? `${data[0].student_id}-${data[0].period_id}` : ''));
      setLoading(false);
    }).catch((reason: unknown) => {
      if (active) {
        setError(reason instanceof Error ? reason.message : 'Data dashboard gagal dimuat.');
        setLoading(false);
      }
    });
    return () => { active = false; };
  }, [user.id]);

  useEffect(() => {
    if (!selectedStudent) return;
    let active = true;
    const { student_id: studentID, period_id: periodID } = selectedStudent;
    void Promise.all([
      api(`/api/logs?user_id=${studentID}&period_id=${periodID}`).then((response) => response.json() as Promise<Log[]>),
      api(`/api/weekly-summary?user_id=${studentID}&period_id=${periodID}`).then((response) => response.json() as Promise<Summary[]>),
      api(`/api/reviews?student_id=${studentID}&period_id=${periodID}`).then((response) => response.json() as Promise<Review[]>),
      api(`/api/final-review?student_id=${studentID}&period_id=${periodID}`).then((response) => response.json() as Promise<FinalReview>),
    ]).then(([periodLogs, periodSummaries, periodReviews, periodFinal]) => {
      if (!active) return;
      setLogs(periodLogs);
      setSummaries(periodSummaries);
      setReviews(periodReviews);
      setFinalReview(periodFinal);
      const selectedReview = periodReviews.find((item) => item.week_number === selectedWeek);
      setGrade(selectedReview ? String(selectedReview.grade) : '');
      setFeedback(selectedReview?.feedback ?? '');
      setFinalGrade(periodFinal ? String(periodFinal.grade) : '');
      setFinalComment(periodFinal?.comment ?? '');
    }).catch((reason: unknown) => {
      if (active) setError(reason instanceof Error ? reason.message : 'Detail log gagal dimuat.');
    });
    return () => { active = false; };
  }, [selectedStudent, selectedWeek, user.id, user.role]);

  const filteredStudents = useMemo(() => students.filter((student) => {
    const query = search.trim().toLowerCase();
    const nameMatches = !query ||
      student.display_name.toLowerCase().includes(query) ||
      student.nim.toLowerCase().includes(query);
    const advisorMatches = !advisorFilter || String(student.advisor_id) === advisorFilter;
    const programMatches = !programFilter || student.program_type === programFilter;
    const status = student.final_grade !== null
      ? 'selesai'
      : student.review_count > 0
        ? 'berjalan'
        : 'belum';
    return nameMatches && advisorMatches && programMatches && (!statusFilter || status === statusFilter);
  }), [students, search, advisorFilter, programFilter, statusFilter]);

  const weeks = selectedStudent
    ? getWeeks(selectedStudent.period_start, selectedStudent.period_end)
    : [];
  const week = weeks.find((item) => item.number === selectedWeek);
  const weekLogs = week
    ? logs.filter((item) => item.date >= week.start && item.date <= week.end)
    : [];
  const currentReview = reviews.find((item) => item.week_number === selectedWeek);
  const currentSummary = summaries.find((item) => item.week_number === selectedWeek);
  const averageGrade = reviews.length
    ? reviews.reduce((total, item) => total + item.grade, 0) / reviews.length
    : 0;
  const activeCount = students.filter((item) => item.period_start <= new Date().toISOString().slice(0, 10) && item.period_end >= new Date().toISOString().slice(0, 10)).length;
  const pendingCount = students.reduce((total, item) => total + Math.max(item.summary_count - item.review_count, 0), 0);
  const missingCurrentWeek = students.filter((item) => item.current_week_logs === 0 && item.period_start <= new Date().toISOString().slice(0, 10) && item.period_end >= new Date().toISOString().slice(0, 10)).length;
  const totalSummaries = students.reduce((total, item) => total + item.summary_count, 0);
  const totalReviewed = students.reduce((total, item) => total + item.review_count, 0);
  const ratingProgress = totalSummaries ? Math.min(Math.round((totalReviewed / totalSummaries) * 100), 100) : 0;
  const totalActivities = students.reduce((total, item) => total + item.log_count, 0);

  const refreshStudents = async () => {
    const response = await api(`/api/role-data?user_id=${user.id}`);
    setStudents((await response.json()) as Student[]);
  };

  const submitReview = async (event: FormEvent) => {
    event.preventDefault();
    if (!selectedStudent) return;
    setError('');
    setMessage('');
    try {
      await api('/api/reviews', jsonOptions({
        reviewer_id: user.id,
        student_id: selectedStudent.student_id,
        period_id: selectedStudent.period_id,
        week_number: selectedWeek,
        grade: Number(grade),
        feedback,
      }));
      setMessage(`Penilaian minggu ${selectedWeek} berhasil disimpan.`);
      const updated = await (await api(`/api/reviews?student_id=${selectedStudent.student_id}&period_id=${selectedStudent.period_id}`)).json() as Review[];
      setReviews(updated);
      await refreshStudents();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Penilaian gagal disimpan.');
    }
  };

  const submitFinalReview = async (event: FormEvent) => {
    event.preventDefault();
    if (!selectedStudent) return;
    setError('');
    setMessage('');
    try {
      const response = await api('/api/final-review', jsonOptions({
        reviewer_id: user.id,
        student_id: selectedStudent.student_id,
        period_id: selectedStudent.period_id,
        grade: Number(finalGrade),
        comment: finalComment,
      }));
      setFinalReview((await response.json()) as NonNullable<FinalReview>);
      setMessage('Nilai akhir periode berhasil disimpan.');
      await refreshStudents();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Nilai akhir gagal disimpan.');
    }
  };

  const saveMapping = async (student: Student) => {
    setError('');
    setMessage('');
    try {
      await api('/api/mapping', jsonOptions({
        coordinator_id: user.id,
        student_id: student.student_id,
        period_id: student.period_id,
        advisor_id: Number(mappingAdvisor || student.advisor_id),
      }, 'PUT'));
      setMessage(`Mapping untuk ${student.display_name} berhasil diperbarui.`);
      await refreshStudents();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Mapping gagal disimpan.');
    }
  };

  const exportStudent = () => {
    if (!selectedStudent) return;
    try {
      openPrintableReport(
        `Rekap Magang - ${selectedStudent.display_name}`,
        makeReportContent(selectedStudent, logs, summaries, reviews, finalReview),
      );
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'PDF gagal dibuka.');
    }
  };

  const exportCollection = () => {
    const groups = advisors.map((advisor) => {
      const entries = students.filter((student) => student.advisor_id === advisor.id);
      if (entries.length === 0) return '';
      return `<h2>${escapeHTML(advisor.display_name)}</h2><table><thead><tr>
        <th>Mahasiswa</th><th>NIM</th><th>Kegiatan</th><th>Nilai akhir</th><th>Status</th>
        </tr></thead><tbody>${entries.map((student) => `<tr>
          <td>${escapeHTML(student.display_name)}</td><td>${escapeHTML(student.nim)}</td>
          <td>${displayProgram(student.program_type)}</td><td>${student.final_grade ?? 'Belum dinilai'}</td>
          <td>${student.final_grade !== null ? 'Selesai' : student.review_count ? 'Berjalan' : 'Belum dinilai'}</td>
        </tr>`).join('')}</tbody></table>`;
    }).join('');
    const unassigned = students.filter((student) => student.advisor_id === 0);
    const unassignedSection = unassigned.length
      ? `<h2>Belum dipetakan</h2><table><thead><tr><th>Mahasiswa</th><th>NIM</th><th>Kegiatan</th><th>Nilai akhir</th><th>Status</th></tr></thead><tbody>${unassigned.map((student) => `<tr><td>${escapeHTML(student.display_name)}</td><td>${escapeHTML(student.nim)}</td><td>${displayProgram(student.program_type)}</td><td>${student.final_grade ?? 'Belum dinilai'}</td><td>${student.final_grade !== null ? 'Selesai' : student.review_count ? 'Berjalan' : 'Belum dinilai'}</td></tr>`).join('')}</tbody></table>`
      : '';
    try {
      openPrintableReport('Rekap Nilai Akhir Mahasiswa Magang', groups + unassignedSection || '<p>Belum ada data mahasiswa.</p>');
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'PDF gagal dibuka.');
    }
  };

  const exportAdvisorCollection = () => {
    const tableRows = students.map((student) => `<tr>
      <td>${escapeHTML(student.display_name)}</td><td>${escapeHTML(student.nim)}</td>
      <td>${displayProgram(student.program_type)}</td><td>${student.review_count}</td>
      <td>${student.final_grade ?? 'Belum dinilai'}</td>
      <td>${student.final_grade !== null ? 'Selesai' : student.review_count ? 'Berjalan' : 'Belum dinilai'}</td>
    </tr>`).join('');
    try {
      openPrintableReport(
        `Rekap Mahasiswa Bimbingan - ${user.display_name}`,
        `<p><b>Dosen Pembimbing:</b> ${escapeHTML(user.display_name)}</p>
        <table><thead><tr><th>Mahasiswa</th><th>NIM</th><th>Kegiatan</th><th>Minggu dinilai</th><th>Nilai akhir</th><th>Status</th></tr></thead>
        <tbody>${tableRows || '<tr><td colspan="6">Belum ada mahasiswa bimbingan.</td></tr>'}</tbody></table>`,
      );
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'PDF gagal dibuka.');
    }
  };

  const exportDashboard = () => {
    if (user.role === 'koordinator') exportCollection();
    else if (user.role === 'dosen') exportAdvisorCollection();
  };

  return (
    <main className="dashboard-shell">
      <header className="topbar">
        <div className="brand"><span className="brand-mark small">LM</span>Log Magang</div>
        <div className="header-actions">
          <span className="user-label">{user.display_name || user.username} · {user.role}</span>
          {(
            <button className="secondary-button" onClick={exportDashboard}>
              {user.role === 'koordinator' ? 'Ekspor rekap PDF' : 'Ekspor rekap bimbingan PDF'}
            </button>
          )}
          <button className="logout-button" onClick={onLogout}>Keluar</button>
        </div>
      </header>

      <section className="dashboard-content role-content">
        <div className="welcome">
          <div>
            <p className="eyebrow">{user.role === 'dosen' ? 'DASHBOARD DOSEN PEMBIMBING' : user.role === 'koordinator' ? 'MONITORING KOORDINATOR' : 'DASHBOARD PEMBIMBING LAPANGAN'}</p>
            <h1>Halo, {user.display_name || user.username}</h1>
            <p className="subtitle">Pantau log kegiatan, perkembangan, dan penilaian mahasiswa.</p>
          </div>
        </div>

        {(error || message) && <div className={error ? 'notice' : 'success'}>{error || message}</div>}

        <div className="stat-grid">
          <article className="stat-card"><span>Mahasiswa aktif</span><strong>{activeCount}</strong></article>
          <article className="stat-card"><span>Log mingguan belum dinilai</span><strong>{pendingCount}</strong></article>
          <article className="stat-card"><span>Belum mengisi minggu ini</span><strong>{missingCurrentWeek}</strong></article>
          <article className="stat-card"><span>Aktivitas tercatat</span><strong>{totalActivities}</strong></article>
          <article className="stat-card"><span>Progres penilaian</span><strong>{ratingProgress}%</strong></article>
          {user.role === 'dosen' && (
            <article className="stat-card"><span>Rata-rata nilai mingguan</span><strong>{selectedStudent && reviews.length ? averageGrade.toFixed(1) : '-'}</strong></article>
          )}
        </div>

        {user.role === 'koordinator' && (
          <section className="log-composer">
            <h2>Distribusi mahasiswa per dosen</h2>
            <div className="distribution-grid">
              {advisors.map((advisor) => (
                <div className="distribution-card" key={advisor.id}>
                  <span>{advisor.display_name}</span>
                  <strong>{students.filter((item) => item.advisor_id === advisor.id).length}</strong>
                </div>
              ))}
              <div className="distribution-card"><span>Belum dipetakan</span><strong>{students.filter((item) => item.advisor_id === 0).length}</strong></div>
            </div>
          </section>
        )}

        <div className="role-layout">
          <section className="log-composer student-list-panel">
            <div className="section-heading"><div><h2>Daftar mahasiswa</h2><p>{filteredStudents.length} periode bimbingan</p></div></div>
            <div className="filter-stack">
              <input aria-label="Cari nama atau NIM" placeholder="Cari nama atau NIM..." value={search} onChange={(event) => setSearch(event.target.value)} />
              {user.role === 'koordinator' && (
                <select aria-label="Filter dosen" value={advisorFilter} onChange={(event) => setAdvisorFilter(event.target.value)}>
                  <option value="">Semua dosen</option>
                  {advisors.map((advisor) => <option value={advisor.id} key={advisor.id}>{advisor.display_name}</option>)}
                </select>
              )}
              {(
                <>
                  <select aria-label="Filter jenis kegiatan" value={programFilter} onChange={(event) => setProgramFilter(event.target.value)}>
                    <option value="">Semua kegiatan</option>
                    <option value="magang">Magang</option>
                    <option value="kerja_praktik">Kerja Praktik</option>
                  </select>
                  <select aria-label="Filter status penilaian" value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)}>
                    <option value="">Semua status</option>
                    <option value="belum">Belum dinilai</option>
                    <option value="berjalan">Berjalan</option>
                    <option value="selesai">Selesai</option>
                  </select>
                </>
              )}
            </div>
            {loading ? <p className="empty-state">Memuat daftar mahasiswa...</p> : filteredStudents.length === 0 ? <p className="empty-state">Belum ada mahasiswa pada daftar ini.</p> : (
              <ul className="student-list">
                {filteredStudents.map((student) => (
                  <li key={`${student.student_id}-${student.period_id}`}>
                    <button className={selectedKey === `${student.student_id}-${student.period_id}` ? 'student-select active' : 'student-select'} onClick={() => {                     setSelectedKey(`${student.student_id}-${student.period_id}`); setSelectedWeek(1); setMappingAdvisor(''); }}>
                      <strong>{student.display_name}</strong><span>{student.nim} · {displayProgram(student.program_type)}</span>
                      <small>{student.advisor_name || 'Dosen belum dipetakan'} · {student.log_count} aktivitas · {student.review_count}/{student.summary_count} minggu dinilai</small>
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </section>

          {selectedStudent && (
            <section className="log-composer role-detail">
              <div className="section-heading">
                <div>
                  <p className="eyebrow">{displayProgram(selectedStudent.program_type).toUpperCase()} · {selectedStudent.nim}</p>
                  <h2>{selectedStudent.display_name}</h2>
                  <p>{dateLabel(selectedStudent.period_start)} – {dateLabel(selectedStudent.period_end)} · Dosen: {selectedStudent.advisor_name || 'Belum dipetakan'}</p>
                </div>
                <button className="secondary-button" onClick={exportStudent}>Ekspor PDF</button>
              </div>

              {user.role === 'koordinator' && (
                <div className="mapping-box">
                  <h3>Validasi mapping pembimbing</h3>
                  <div className="date-grid">
                    <select aria-label="Dosen pembimbing" value={mappingAdvisor || selectedStudent.advisor_id || ''} onChange={(event) => setMappingAdvisor(event.target.value)}>
                      <option value="">Pilih dosen</option>{advisors.map((advisor) => <option key={advisor.id} value={advisor.id}>{advisor.display_name}</option>)}
                    </select>
                    <div className="mapping-info">Perusahaan: {selectedStudent.company_name || '-'} · PIC: {selectedStudent.pic_name || '-'}</div>
                  </div>
                  <button className="secondary-button" onClick={() => void saveMapping(selectedStudent)}>Simpan mapping</button>
                </div>
              )}

              <div className="week-tabs">
                {weeks.map((item) => <button key={item.number} className={selectedWeek === item.number ? 'week-tab active' : 'week-tab'} onClick={() => setSelectedWeek(item.number)}>
                  Minggu {item.number}<small>{dateLabel(item.start)}</small>
                </button>)}
              </div>

              <div className="role-week-heading">
                <h3>Log aktivitas · Minggu {selectedWeek}</h3>
                {currentReview && Date.parse(currentReview.student_updated_at) > Date.parse(currentReview.reviewed_at) && <span className="revision-badge">Ada perubahan baru</span>}
                {currentReview && <span className="count-badge">Nilai {currentReview.grade}</span>}
              </div>
              {currentReview && <p className="feedback-box"><b>Feedback dosen:</b> {currentReview.feedback || 'Tidak ada catatan.'}</p>}
              {currentReview && currentReview.student_updated_at && <p className="muted-text">Terakhir diperbarui {formatTimestamp(currentReview.student_updated_at)}</p>}

              {weekLogs.length === 0 ? <p className="empty-state">Belum ada aktivitas pada minggu ini.</p> : (
                <ul className="log-list">
                  {weekLogs.map((item) => <li className="log-item" key={item.id}>
                    <div className="log-icon">✓</div><div className="log-body"><strong>{item.activity}</strong>
                      <p>{dateLabel(item.date)} · {item.start_time}–{item.end_time} · PIC: {item.pic}</p><p className="result">{item.result}</p>
                    </div>
                  </li>)}
                </ul>
              )}

              {currentSummary && <div className="weekly-view">
                <h3>Kesimpulan mingguan</h3>
                <p><b>Pencapaian:</b> {currentSummary.achievement}</p>
                <p><b>Masalah:</b> {currentSummary.problems || 'Tidak ada'}</p>
                <p><b>Rencana minggu depan:</b> {currentSummary.next_plan}</p>
              </div>}

              <p className="verification-status">Perusahaan: {selectedStudent.company_name || '-'} · PIC lapangan: {selectedStudent.pic_name || '-'}</p>

              {user.role === 'dosen' && (
                <>
                  <form className="form-stack review-form" onSubmit={(event) => void submitReview(event)}>
                    <h3>Penilaian mingguan</h3>
                    <label>Nilai (0–100)</label><input type="number" min="0" max="100" step="0.1" value={grade} onChange={(event) => setGrade(event.target.value)} required />
                    <label>Catatan / feedback</label><textarea value={feedback} onChange={(event) => setFeedback(event.target.value)} />
                    <button className="primary-button">Simpan nilai minggu {selectedWeek}</button>
                  </form>

                  <form className="form-stack review-form final-review-form" onSubmit={(event) => void submitFinalReview(event)}>
                    <h3>Nilai akhir sesi</h3>
                    <p className="subtitle">Rata-rata nilai mingguan: {reviews.length ? averageGrade.toFixed(1) : 'Belum ada nilai mingguan'}</p>
                    <label>Nilai akhir (0–100)</label><input type="number" min="0" max="100" step="0.1" value={finalGrade} onChange={(event) => setFinalGrade(event.target.value)} required />
                    <label>Komentar penutup</label><textarea value={finalComment} onChange={(event) => setFinalComment(event.target.value)} />
                    <button className="primary-button">Simpan nilai akhir</button>
                  </form>
                </>
              )}

              {user.role === 'dosen' && finalReview && <p className="final-grade-box">Nilai akhir sesi: <strong>{finalReview.grade}</strong> · {finalReview.comment || 'Tanpa komentar'}</p>}
            </section>
          )}
        </div>
      </section>
    </main>
  );
}
