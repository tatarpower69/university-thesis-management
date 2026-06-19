<template>
  <div>
    <!-- Developer Mode Role Switcher (Shown always at the top for testing) -->
    <div class="role-switcher-banner">
      <div class="role-switcher-label">
        <span>🛡️ Astana IT University - Military Department Thesis Portal</span>
        <span class="badge badge-active">Demo Mode</span>
      </div>
      <div style="display: flex; align-items: center; gap: 10px;">
        <span style="font-size: 13px; color: var(--text-muted);">Quick Role Switcher:</span>
        <select :value="currentUser ? currentUser.role : ''" @change="switchRole($event.target.value)" class="role-selector">
          <option value="" disabled>Select Role...</option>
          <option value="student">Student (Ilnur Saipiev)</option>
          <option value="supervisor">Supervisor (Vasily Abramov)</option>
          <option value="reviewer">Reviewer (Dmitry Ivanov)</option>
          <option value="admin">Administrator (Bakgeldi Alkhabay)</option>
        </select>
        <button v-if="token" @click="logout" class="btn btn-secondary" style="padding: 6px 12px; font-size: 11px;">Logout</button>
      </div>
    </div>

    <!-- 1. LOGIN SCREEN -->
    <div v-if="!token" class="login-wrapper">
      <div class="login-card glass-panel">
        <h2 class="login-title">Sign In</h2>
        <p class="login-subtitle">Thesis Management System</p>
        
        <form @submit.prevent="handleLogin">
          <div class="form-group">
            <label>Academic Email</label>
            <input type="email" v-model="loginForm.email" required placeholder="name@aitu.edu.kz" class="input-control" />
          </div>
          <div class="form-group">
            <label>Password</label>
            <input type="password" v-model="loginForm.password" required placeholder="••••••••" class="input-control" />
          </div>
          
          <div v-if="loginError" style="color: var(--color-danger); font-size: 13px; margin-bottom: 15px; text-align: center;">
            {{ loginError }}
          </div>

          <button type="submit" class="btn btn-primary" style="width: 100%; margin-top: 10px;" :disabled="loading">
            {{ loading ? 'Authenticating...' : 'Sign In' }}
          </button>
        </form>

        <div style="margin-top: 25px; border-top: 1px solid rgba(255,255,255,0.05); padding-top: 15px;">
          <p style="font-size: 12px; color: var(--text-muted); text-align: center; margin-bottom: 8px;">Demo Accounts (Password: password123):</p>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 8px; font-size: 11px;">
            <a @click.prevent="quickFill('student@aitu.edu.kz')" style="cursor:pointer; text-align:center;">Student</a>
            <a @click.prevent="quickFill('supervisor@aitu.edu.kz')" style="cursor:pointer; text-align:center;">Supervisor</a>
            <a @click.prevent="quickFill('reviewer@aitu.edu.kz')" style="cursor:pointer; text-align:center;">Reviewer</a>
            <a @click.prevent="quickFill('admin@aitu.edu.kz')" style="cursor:pointer; text-align:center;">Admin</a>
          </div>
        </div>
      </div>
    </div>

    <!-- 2. MAIN APPLICATION WORKSPACE -->
    <div v-else class="app-container">
      <!-- SIDEBAR NAVIGATION -->
      <aside class="sidebar">
        <div class="sidebar-logo">
          <span>🛡️ AITU Thesis</span>
        </div>
        
        <ul class="sidebar-menu">
          <li @click="activeTab = 'dashboard'" class="sidebar-item" :class="{ active: activeTab === 'dashboard' }">
            <span>📊 Dashboard</span>
          </li>
          <li @click="activeTab = 'topics'" class="sidebar-item" :class="{ active: activeTab === 'topics' }">
            <span>📝 Thesis Topics</span>
          </li>
          <li v-if="currentUser.role === 'student' || currentUser.role === 'supervisor'" @click="activeTab = 'milestones'" class="sidebar-item" :class="{ active: activeTab === 'milestones' }">
            <span>🗺️ Milestones</span>
          </li>
          <li @click="activeTab = 'submissions'" class="sidebar-item" :class="{ active: activeTab === 'submissions' }">
            <span>📁 Submissions</span>
          </li>
          <li @click="activeTab = 'defenses'" class="sidebar-item" :class="{ active: activeTab === 'defenses' }">
            <span>📅 Defense Schedule</span>
          </li>
          <li v-if="currentUser.role === 'admin'" @click="activeTab = 'assignments'" class="sidebar-item" :class="{ active: activeTab === 'assignments' }">
            <span>🤝 Manage Assignments</span>
          </li>
          <li v-if="currentUser.role === 'admin'" @click="activeTab = 'reports'" class="sidebar-item" :class="{ active: activeTab === 'reports' }">
            <span>📈 Analytics Reports</span>
          </li>
        </ul>

        <div class="sidebar-user">
          <div style="font-size: 14px; font-weight: 700; color: white;">{{ currentUser.first_name }} {{ currentUser.last_name }}</div>
          <div style="font-size: 11px; text-transform: uppercase; letter-spacing: 0.05em; color: var(--color-primary); font-weight: 700;">
            Role: {{ currentUser.role }}
          </div>
          <div style="font-size: 12px; color: var(--text-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
            {{ currentUser.email }}
          </div>
        </div>
      </aside>

      <!-- MAIN APP CONTENT PANELS -->
      <main class="main-content">
        <!-- HEADER -->
        <header class="header">
          <div>
            <h1 style="font-size: 24px; text-transform: capitalize;">{{ activeTab }} Overview</h1>
            <p style="font-size: 13px; color: var(--text-muted);">Manage final-year project timelines, files, and evaluations.</p>
          </div>
          <div class="badge badge-available">A.Y. 2026-2027</div>
        </header>

        <!-- Dynamic Success / Error Toast banners -->
        <div v-if="statusMessage" class="glass-panel" style="padding: 12px 20px; margin-bottom: 20px; border-color: var(--color-success); background: rgba(16, 185, 129, 0.1);">
          <span style="color: var(--color-success); font-size: 14px; font-weight: 600;">✓ {{ statusMessage }}</span>
        </div>
        <div v-if="errorMessage" class="glass-panel" style="padding: 12px 20px; margin-bottom: 20px; border-color: var(--color-danger); background: rgba(239, 68, 68, 0.1);">
          <span style="color: var(--color-danger); font-size: 14px; font-weight: 600;">⚠️ {{ errorMessage }}</span>
        </div>

        <!-- TABS CONTENT -->

        <!-- TAB: DASHBOARD -->
        <div v-if="activeTab === 'dashboard'">
          <!-- Stats Summary widgets -->
          <div class="dashboard-grid">
            <div class="glass-panel stat-card">
              <div class="stat-icon">📚</div>
              <div>
                <div class="stat-value">{{ topics.length }}</div>
                <div class="stat-label">Total Topics</div>
              </div>
            </div>
            <div class="glass-panel stat-card">
              <div class="stat-icon">📂</div>
              <div>
                <div class="stat-value">{{ submissions.length }}</div>
                <div class="stat-label">Submitted Files</div>
              </div>
            </div>
            <div class="glass-panel stat-card">
              <div class="stat-icon">🎓</div>
              <div>
                <div class="stat-value">{{ defenses.length }}</div>
                <div class="stat-label">Scheduled Defenses</div>
              </div>
            </div>
          </div>

          <!-- Student Milestone visual bar on student dashboard -->
          <div v-if="currentUser.role === 'student'" class="glass-panel milestones-wrapper" style="margin-bottom: 30px;">
            <h3>My Graduation milestones</h3>
            <p style="font-size: 12px; color: var(--text-muted); margin-bottom: 15px;">Track your thesis progression. Submit documents to advance stages.</p>
            
            <div class="milestones-container">
              <div class="milestones-line">
                <div class="milestones-line-fill" :style="{ width: studentCompletionPercent + '%' }"></div>
              </div>
              <div v-for="(m, index) in studentMilestones" :key="m.id" class="milestone-node" :class="m.status">
                <div class="milestone-circle">{{ index + 1 }}</div>
                <div class="milestone-label">{{ m.name }}</div>
              </div>
            </div>
          </div>

          <!-- Pending Topic approvals list for supervisor -->
          <div v-if="currentUser.role === 'supervisor'" class="glass-panel" style="padding: 24px; margin-bottom: 30px;">
            <h3>Pending Topic Approvals / Custom Proposals</h3>
            <div class="table-container">
              <table class="table">
                <thead>
                  <tr>
                    <th>Title</th>
                    <th>Student Name</th>
                    <th>Date Requested</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="t in pendingTopics" :key="t.id">
                    <td style="font-weight: 600;">{{ t.title }}</td>
                    <td>{{ t.student ? t.student.first_name + ' ' + t.student.last_name : 'Custom Proposal' }}</td>
                    <td>{{ formatDate(t.created_at) }}</td>
                    <td>
                      <button @click="approveTopic(t.id, true)" class="btn btn-primary" style="padding: 6px 12px; font-size: 12px; margin-right: 8px;">Approve</button>
                      <button @click="approveTopic(t.id, false)" class="btn btn-secondary" style="padding: 6px 12px; font-size: 12px;">Reject</button>
                    </td>
                  </tr>
                  <tr v-if="pendingTopics.length === 0">
                    <td colspan="4" style="text-align: center; color: var(--text-dim); padding: 20px;">No pending approvals.</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Main Info Dashboard body -->
          <div class="glass-panel" style="padding: 24px;">
            <h3>Recent Announcements</h3>
            <div style="margin-top: 20px; display: flex; flex-direction: column; gap: 15px;">
              <div style="border-left: 3px solid var(--color-primary); padding-left: 15px;">
                <h4 style="font-size: 15px;">Defense Scheduling Guidelines published</h4>
                <p style="font-size: 13px; color: var(--text-muted);">Administrators have initiated scheduling final defenses for 2026 graduates. Check the Defense tab for your details.</p>
                <small style="font-size: 11px; color: var(--text-dim);">June 22, 2026</small>
              </div>
              <div style="border-left: 3px solid var(--color-success); padding-left: 15px;">
                <h4 style="font-size: 15px;">Document Upload Limit Notice</h4>
                <p style="font-size: 13px; color: var(--text-muted);">Ensure all uploaded drafts are in PDF format. Keep document file sizes below 20MB.</p>
                <small style="font-size: 11px; color: var(--text-dim);">June 15, 2026</small>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB: TOPICS -->
        <div v-if="activeTab === 'topics'" class="glass-panel" style="padding: 24px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
            <h3>Available Thesis Topics</h3>
            <!-- Button to propose topic for students or create topic for supervisors -->
            <button v-if="currentUser.role === 'student' || currentUser.role === 'supervisor'" @click="showTopicForm = !showTopicForm" class="btn btn-primary">
              {{ showTopicForm ? 'Cancel' : (currentUser.role === 'student' ? 'Propose Custom Topic' : 'Add Topic') }}
            </button>
          </div>

          <!-- Topic Proposal Form -->
          <div v-if="showTopicForm" class="glass-panel" style="padding: 20px; margin-bottom: 20px; border-color: var(--color-primary);">
            <h4>{{ currentUser.role === 'student' ? 'Propose Custom Topic' : 'Create New Topic' }}</h4>
            <form @submit.prevent="createTopic" style="margin-top: 15px;">
              <div class="form-group">
                <label>Topic Title</label>
                <input type="text" v-model="topicForm.title" required placeholder="e.g. Tactical mesh simulation" class="input-control" />
              </div>
              <div class="form-group">
                <label>Detailed Description</label>
                <textarea v-model="topicForm.description" required rows="4" placeholder="Detail the research scope and goals..." class="input-control" style="resize:vertical;"></textarea>
              </div>
              <div v-if="currentUser.role === 'student'" class="form-group">
                <label>Target Academic Supervisor</label>
                <select v-model="topicForm.supervisor_id" required class="input-control">
                  <option v-for="s in supervisorsList" :key="s.id" :value="s.id">{{ s.first_name }} {{ s.last_name }}</option>
                </select>
              </div>
              <button type="submit" class="btn btn-primary" :disabled="loading">Submit Topic</button>
            </form>
          </div>

          <!-- Topics Table -->
          <div class="table-container">
            <table class="table">
              <thead>
                <tr>
                  <th>Topic Title</th>
                  <th>Supervisor</th>
                  <th>Status</th>
                  <th>Claimant Student</th>
                  <th>Action</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="t in topics" :key="t.id">
                  <td style="font-weight: 600; max-width: 300px;">
                    <div>{{ t.title }}</div>
                    <small style="color: var(--text-muted); font-weight: normal; display: block; margin-top: 5px;">{{ t.description }}</small>
                  </td>
                  <td>{{ t.supervisor ? t.supervisor.first_name + ' ' + t.supervisor.last_name : 'Not Assigned' }}</td>
                  <td>
                    <span :class="'badge badge-' + t.status">{{ t.status }}</span>
                  </td>
                  <td>{{ t.student ? t.student.first_name + ' ' + t.student.last_name : 'None' }}</td>
                  <td>
                    <button v-if="currentUser.role === 'student' && t.status === 'available'" @click="claimTopic(t.id)" class="btn btn-primary" style="padding: 6px 12px; font-size: 11px;">
                      Claim Topic
                    </button>
                    <span v-else style="color: var(--text-dim); font-size: 12px;">No Actions</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- TAB: MILESTONES (For supervisor view) -->
        <div v-if="activeTab === 'milestones' && currentUser.role === 'supervisor'" class="glass-panel" style="padding: 24px;">
          <h3>Student Milestones tracking</h3>
          <p style="font-size: 13px; color: var(--text-muted); margin-bottom: 20px;">Select a student from your assignments to review their milestone completion.</p>

          <div class="form-group" style="max-width: 320px;">
            <label>Select Supervised Student</label>
            <select v-model="selectedStudentForMilestones" @change="fetchStudentMilestones($event.target.value)" class="input-control">
              <option value="" disabled>Choose student...</option>
              <option v-for="a in mySupervisedAssignments" :key="a.id" :value="a.student_id">
                {{ a.student.first_name }} {{ a.student.last_name }}
              </option>
            </select>
          </div>

          <div v-if="selectedStudentForMilestones && studentMilestones.length > 0">
            <h4 style="margin-bottom: 15px;">Milestone Status for Selected Student:</h4>
            <div class="table-container">
              <table class="table">
                <thead>
                  <tr>
                    <th>Milestone Name</th>
                    <th>Current Status</th>
                    <th>Date Signed Off</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="m in studentMilestones" :key="m.id">
                    <td style="font-weight:600;">{{ m.name }}</td>
                    <td>
                      <span :class="'badge badge-' + m.status">{{ m.status }}</span>
                    </td>
                    <td>{{ m.completed_at ? formatDate(m.completed_at) : '-' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- TAB: SUBMISSIONS -->
        <div v-if="activeTab === 'submissions'" class="glass-panel" style="padding: 24px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
            <h3>Document Submissions Portal</h3>
            <button v-if="currentUser.role === 'student'" @click="showUploadForm = !showUploadForm" class="btn btn-primary">
              {{ showUploadForm ? 'Cancel' : 'Upload Document' }}
            </button>
          </div>

          <!-- Document Upload Form (Student Only) -->
          <div v-if="showUploadForm" class="glass-panel" style="padding: 20px; margin-bottom: 20px; border-color: var(--color-primary);">
            <h4>Upload Thesis Document / Report</h4>
            <form @submit.prevent="uploadDocument" style="margin-top: 15px;">
              <div class="form-group">
                <label>Document Title</label>
                <input type="text" v-model="uploadForm.title" required placeholder="e.g. Chapter 1 Literature review draft" class="input-control" />
              </div>
              <div class="form-group">
                <label>Document Type</label>
                <select v-model="uploadForm.file_type" required class="input-control">
                  <option value="proposal">Thesis Proposal</option>
                  <option value="progress_report">Midterm Progress Report</option>
                  <option value="draft">Thesis Draft</option>
                  <option value="final">Final Thesis Document</option>
                </select>
              </div>
              <div class="form-group">
                <label>Select File (PDF or DOCX)</label>
                <input type="file" @change="handleFileChange" required class="input-control" style="background:transparent; border:none; padding-left:0;" />
              </div>
              <button type="submit" class="btn btn-primary" :disabled="loading">Upload File</button>
            </form>
          </div>

          <!-- Submissions History List -->
          <div class="table-container">
            <table class="table">
              <thead>
                <tr>
                  <th>Document Details</th>
                  <th>Type</th>
                  <th>Submitted By</th>
                  <th>Version</th>
                  <th>Upload Date</th>
                  <th>Action / Evaluation</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="s in submissions" :key="s.id">
                  <td style="font-weight: 600;">
                    <div>{{ s.title }}</div>
                    <small style="color: var(--text-dim); display:block; font-weight:normal; margin-top:5px;">Path: {{ s.file_path }}</small>
                  </td>
                  <td><span class="badge badge-active">{{ s.file_type }}</span></td>
                  <td>Student #{{ s.student_id }}</td>
                  <td><span class="badge badge-available">v{{ s.version }}</span></td>
                  <td>{{ formatDate(s.created_at) }}</td>
                  <td>
                    <div style="display:flex; gap:10px; align-items:center;">
                      <a :href="backendURL + '/api/submissions/' + s.id + '/download'" target="_blank" class="btn btn-secondary" style="padding: 6px 12px; font-size: 11px;">
                        ⬇ Download
                      </a>
                      <button v-if="currentUser.role === 'supervisor' || currentUser.role === 'reviewer'" @click="openReviewModal(s)" class="btn btn-primary" style="padding: 6px 12px; font-size: 11px;">
                        ✍ Review
                      </button>
                    </div>
                  </td>
                </tr>
                <tr v-if="submissions.length === 0">
                  <td colspan="6" style="text-align: center; color: var(--text-dim); padding: 20px;">No submissions found.</td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Review Modal (Overlay Card) -->
          <div v-if="reviewModalSub" class="glass-panel" style="margin-top: 30px; padding: 24px; border-color: var(--color-secondary);">
            <h4>Review Document: "{{ reviewModalSub.title }}" (Version: v{{ reviewModalSub.version }})</h4>
            <form @submit.prevent="submitReview" style="margin-top: 15px;">
              <div class="form-group">
                <label>Decision Status</label>
                <select v-model="reviewForm.status" required class="input-control">
                  <option value="approved">Approve Submission</option>
                  <option value="revision_requested">Request Corrections (Revision)</option>
                </select>
              </div>
              <div class="form-group">
                <label>Review comments</label>
                <textarea v-model="reviewForm.comments" required rows="4" placeholder="Detail any corrections or recommendations..." class="input-control"></textarea>
              </div>
              <div class="form-group">
                <label>Score (Optional, 0-100)</label>
                <input type="number" v-model.number="reviewForm.score" min="0" max="100" class="input-control" placeholder="e.g. 85" />
              </div>
              <div style="display:flex; gap:10px;">
                <button type="submit" class="btn btn-primary" :disabled="loading">Submit Review</button>
                <button type="button" @click="reviewModalSub = null" class="btn btn-secondary">Cancel</button>
              </div>
            </form>
          </div>
        </div>

        <!-- TAB: DEFENSES -->
        <div v-if="activeTab === 'defenses'" class="glass-panel" style="padding: 24px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
            <h3>Final Thesis Defenses Schedule</h3>
            <button v-if="currentUser.role === 'admin'" @click="showDefenseForm = !showDefenseForm" class="btn btn-primary">
              {{ showDefenseForm ? 'Cancel' : 'Schedule Defense' }}
            </button>
          </div>

          <!-- Schedule Defense Form (Admin Only) -->
          <div v-if="showDefenseForm" class="glass-panel" style="padding: 20px; margin-bottom: 20px; border-color: var(--color-primary);">
            <h4>Schedule Graduation Defense</h4>
            <form @submit.prevent="scheduleDefense" style="margin-top: 15px;">
              <div class="form-group">
                <label>Select Student</label>
                <select v-model="defenseForm.student_id" required class="input-control">
                  <option v-for="a in assignments" :key="a.id" :value="a.student_id">
                    {{ a.student.first_name }} {{ a.student.last_name }}
                  </option>
                </select>
              </div>
              <div class="form-group">
                <label>Defense Date & Time</label>
                <input type="datetime-local" v-model="defenseForm.defense_date" required class="input-control" />
              </div>
              <div class="form-group">
                <label>Room / Online Link</label>
                <input type="text" v-model="defenseForm.location" required placeholder="e.g. Astana IT University Room 403 or Zoom link" class="input-control" />
              </div>
              <div class="form-group">
                <label>Committee Panel Members (Comma separated names)</label>
                <input type="text" v-model="defenseForm.committee_members" required placeholder="e.g. Abramov V.M., Ivanov D., Alkhabay B." class="input-control" />
              </div>
              <button type="submit" class="btn btn-primary" :disabled="loading">Publish Schedule</button>
            </form>
          </div>

          <!-- Defenses List Table -->
          <div class="table-container">
            <table class="table">
              <thead>
                <tr>
                  <th>Student Name</th>
                  <th>Defense Date & Time</th>
                  <th>Location / Room</th>
                  <th>Committee Panel</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="d in defenses" :key="d.id">
                  <td style="font-weight: 600;">{{ d.student ? d.student.first_name + ' ' + d.student.last_name : 'Student #' + d.student_id }}</td>
                  <td>{{ formatDefenseDate(d.defense_date) }}</td>
                  <td><span class="badge badge-available">{{ d.location }}</span></td>
                  <td>{{ d.committee_members }}</td>
                  <td>
                    <button v-if="currentUser.role === 'reviewer' || currentUser.role === 'supervisor'" @click="openGradingModal(d)" class="btn btn-primary" style="padding: 6px 12px; font-size: 11px;">
                      🎓 Log Score
                    </button>
                    <span v-else style="color:var(--text-dim); font-size:12px;">No actions</span>
                  </td>
                </tr>
                <tr v-if="defenses.length === 0">
                  <td colspan="5" style="text-align: center; color: var(--text-dim); padding: 20px;">No defenses scheduled yet.</td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Evaluation Form (Overlay card) -->
          <div v-if="gradingModalDefense" class="glass-panel" style="margin-top: 30px; padding: 24px; border-color: var(--color-secondary);">
            <h4>Submit Committee Grade</h4>
            <form @submit.prevent="submitEvaluation" style="margin-top: 15px;">
              <div class="form-group">
                <label>Defense Score (0-100)</label>
                <input type="number" v-model.number="evaluationForm.score" required min="0" max="100" class="input-control" placeholder="e.g. 90" />
              </div>
              <div class="form-group">
                <label>Evaluation Comments</label>
                <textarea v-model="evaluationForm.comments" required rows="4" placeholder="Feedback on presentation, slides, and answers..." class="input-control"></textarea>
              </div>
              <div style="display:flex; gap:10px;">
                <button type="submit" class="btn btn-primary" :disabled="loading">Submit Score</button>
                <button type="button" @click="gradingModalDefense = null" class="btn btn-secondary">Cancel</button>
              </div>
            </form>
          </div>
        </div>

        <!-- TAB: ASSIGNMENTS (Admin Only) -->
        <div v-if="activeTab === 'assignments' && currentUser.role === 'admin'" class="glass-panel" style="padding: 24px;">
          <h3>Manage Academic Pairings</h3>
          <p style="font-size: 13px; color: var(--text-muted); margin-bottom: 20px;">Pair students with thesis supervisors and reviewers, managing workloads.</p>

          <!-- Assignment Form -->
          <div class="glass-panel" style="padding: 20px; margin-bottom: 20px; border-color: var(--color-primary);">
            <h4>Create Student Supervisor & Reviewer Pairing</h4>
            <form @submit.prevent="createAssignment" style="margin-top: 15px; display: grid; grid-template-columns: 1fr 1fr; gap: 20px;">
              <div class="form-group">
                <label>Select Student</label>
                <select v-model="assignmentForm.student_id" required class="input-control">
                  <option v-for="st in studentsList" :key="st.id" :value="st.id">{{ st.first_name }} {{ st.last_name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label>Select Supervisor</label>
                <select v-model="assignmentForm.supervisor_id" required class="input-control">
                  <option v-for="su in supervisorsList" :key="su.id" :value="su.id">{{ su.first_name }} {{ su.last_name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label>Select Reviewer</label>
                <select v-model="assignmentForm.reviewer_id" class="input-control">
                  <option :value="null">Unassigned</option>
                  <option v-for="re in reviewersList" :key="re.id" :value="re.id">{{ re.first_name }} {{ re.last_name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label>Academic Year</label>
                <input type="text" v-model="assignmentForm.academic_year" required placeholder="2026-2027" class="input-control" />
              </div>
              <button type="submit" class="btn btn-primary" style="grid-column: span 2;" :disabled="loading">Assign Pairing</button>
            </form>
          </div>

          <!-- Assignments Table -->
          <div class="table-container">
            <table class="table">
              <thead>
                <tr>
                  <th>Student</th>
                  <th>Supervisor</th>
                  <th>Reviewer</th>
                  <th>Academic Year</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="a in assignments" :key="a.id">
                  <td style="font-weight: 600;">{{ a.student ? a.student.first_name + ' ' + a.student.last_name : 'Student #' + a.student_id }}</td>
                  <td>{{ a.supervisor ? a.supervisor.first_name + ' ' + a.supervisor.last_name : 'Supervisor #' + a.supervisor_id }}</td>
                  <td>{{ a.reviewer ? a.reviewer.first_name + ' ' + a.reviewer.last_name : 'Not Assigned' }}</td>
                  <td>{{ a.academic_year }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- TAB: REPORTS (Admin Only) -->
        <div v-if="activeTab === 'reports' && currentUser.role === 'admin'" class="glass-panel" style="padding: 24px;">
          <h3>Academic Analytics and Reports</h3>
          <p style="font-size: 13px; color: var(--text-muted); margin-bottom: 25px;">Track student milestone distributions, supervisor workload, and average committee scores.</p>

          <div class="dashboard-grid">
            <!-- 1. Supervisor Workloads -->
            <div class="glass-panel" style="padding: 20px;">
              <h4>Supervisor Active Student Workloads</h4>
              <div class="analytics-chart-bar-container">
                <div v-for="w in reportsData.workloads" :key="w.id" class="analytics-chart-bar-row">
                  <div class="analytics-chart-bar-label">{{ w.name }}</div>
                  <div class="analytics-chart-bar-fill-wrapper">
                    <!-- Max scale is 5 students for demo -->
                    <div class="analytics-chart-bar-fill" :style="{ width: Math.min((w.students / 5) * 100, 100) + '%' }"></div>
                  </div>
                  <div class="analytics-chart-bar-value">{{ w.students }}</div>
                </div>
                <div v-if="!reportsData.workloads || reportsData.workloads.length === 0" style="color:var(--text-dim); text-align:center; padding: 20px;">
                  No workload allocations.
                </div>
              </div>
            </div>

            <!-- 2. Final Defense Results -->
            <div class="glass-panel" style="padding: 20px;">
              <h4>Graduation Defense Grades</h4>
              <div class="table-container">
                <table class="table" style="font-size: 12px;">
                  <thead>
                    <tr>
                      <th>Student</th>
                      <th>Avg Score</th>
                      <th>Verdict</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="ev in reportsData.evaluations" :key="ev.student_id">
                      <td style="font-weight: 600;">{{ ev.student_name }}</td>
                      <td>{{ ev.average_score.toFixed(1) }}</td>
                      <td>
                        <span :class="ev.result === 'Pass' ? 'badge badge-approved' : 'badge badge-revision'">
                          {{ ev.result }}
                        </span>
                      </td>
                    </tr>
                    <tr v-if="!reportsData.evaluations || reportsData.evaluations.length === 0">
                      <td colspan="3" style="text-align: center; color: var(--text-dim); padding: 10px;">No scores logged.</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <!-- Milestones Progress Metrics -->
          <div class="glass-panel" style="padding: 20px;">
            <h4>Milestones Progress Distribution</h4>
            <div class="table-container">
              <table class="table">
                <thead>
                  <tr>
                    <th>Milestone Phase</th>
                    <th>Status</th>
                    <th>Student Count</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="m in reportsData.milestones" :key="m.name + m.status">
                    <td style="font-weight: 600;">{{ m.name }}</td>
                    <td><span :class="'badge badge-' + m.status">{{ m.status }}</span></td>
                    <td style="font-weight: 700;">{{ m.count }}</td>
                  </tr>
                  <tr v-if="!reportsData.milestones || reportsData.milestones.length === 0">
                    <td colspan="3" style="text-align: center; color: var(--text-dim); padding: 20px;">No milestone data.</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

      </main>
    </div>
  </div>
</template>

<script>
import { ref, reactive, onMounted, computed } from 'vue'

export default {
  name: 'App',
  setup() {
    const backendURL = 'http://localhost:8080'

    // Application state
    const token = ref(localStorage.getItem('token') || '')
    const currentUser = ref(null)
    const activeTab = ref('dashboard')
    const loading = ref(false)

    // Banners / Toasts
    const statusMessage = ref('')
    const errorMessage = ref('')

    // Form inputs
    const loginForm = reactive({ email: '', password: '' })
    const loginError = ref('')

    const topicForm = reactive({ title: '', description: '', supervisor_id: null })
    const showTopicForm = ref(false)

    const uploadForm = reactive({ title: '', file_type: 'proposal' })
    const uploadFile = ref(null)
    const showUploadForm = ref(false)

    const reviewForm = reactive({ submission_id: null, comments: '', score: null, status: 'approved' })
    const reviewModalSub = ref(null)

    const defenseForm = reactive({ student_id: null, defense_date: '', location: '', committee_members: '' })
    const showDefenseForm = ref(false)

    const evaluationForm = reactive({ defense_id: null, score: null, comments: '' })
    const gradingModalDefense = ref(null)

    const assignmentForm = reactive({ student_id: null, supervisor_id: null, reviewer_id: null, academic_year: '2026-2027' })

    // Lists loaded from backend
    const topics = ref([])
    const assignments = ref([])
    const submissions = ref([])
    const defenses = ref([])
    const studentMilestones = ref([])
    const reportsData = ref({ milestones: [], workloads: [], evaluations: [] })

    // User sublists
    const studentsList = ref([])
    const supervisorsList = ref([])
    const reviewersList = ref([])

    // Active student tracking for supervisor milestone view
    const selectedStudentForMilestones = ref('')

    // -------------------------------------------------------------
    // Lifecycle hooks
    // -------------------------------------------------------------
    onMounted(async () => {
      if (token.value) {
        await fetchProfile()
      }
    })

    // -------------------------------------------------------------
    // Helper formatters
    // -------------------------------------------------------------
    const formatDate = (dateStr) => {
      if (!dateStr) return '-'
      const date = new Date(dateStr)
      return date.toLocaleDateString('en-GB', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })
    }

    const formatDefenseDate = (dateStr) => {
      if (!dateStr) return '-'
      const date = new Date(dateStr)
      return date.toLocaleString('en-US', { weekday: 'short', month: 'short', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit' })
    }

    // -------------------------------------------------------------
    // Computed Properties
    // -------------------------------------------------------------
    const pendingTopics = computed(() => {
      return topics.value.filter(t => t.status === 'pending')
    })

    const mySupervisedAssignments = computed(() => {
      if (!currentUser.value || currentUser.value.role !== 'supervisor') return []
      return assignments.value.filter(a => a.supervisor_id === currentUser.value.id)
    })

    const studentCompletionPercent = computed(() => {
      if (studentMilestones.value.length === 0) return 0
      const completed = studentMilestones.value.filter(m => m.status === 'completed').length
      return (completed / studentMilestones.value.length) * 100
    })

    // -------------------------------------------------------------
    // API Fetch Operations
    // -------------------------------------------------------------
    const showStatus = (msg) => {
      statusMessage.value = msg
      setTimeout(() => statusMessage.value = '', 4000)
    }

    const showError = (msg) => {
      errorMessage.value = msg
      setTimeout(() => errorMessage.value = '', 4000)
    }

    const requestHeaders = () => {
      return {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token.value}`
      }
    }

    const fetchProfile = async () => {
      try {
        const res = await fetch(`${backendURL}/api/auth/me`, { headers: requestHeaders() })
        if (res.ok) {
          currentUser.value = await res.json()
          loadWorkspaceData()
        } else {
          logout()
        }
      } catch (err) {
        showError('Cannot connect to Go backend!')
      }
    }

    const loadWorkspaceData = () => {
      fetchTopics()
      fetchSubmissions()
      fetchDefenses()
      fetchAssignments()

      if (currentUser.value.role === 'student') {
        fetchStudentMilestones(currentUser.value.id)
      }

      if (currentUser.value.role === 'admin') {
        fetchUsers()
        fetchReports()
      }
    }

    const fetchUsers = async () => {
      try {
        const sRes = await fetch(`${backendURL}/api/users?role=student`, { headers: requestHeaders() })
        if (sRes.ok) studentsList.value = await sRes.json()

        const suRes = await fetch(`${backendURL}/api/users?role=supervisor`, { headers: requestHeaders() })
        if (suRes.ok) supervisorsList.value = await suRes.json()

        const rRes = await fetch(`${backendURL}/api/users?role=reviewer`, { headers: requestHeaders() })
        if (rRes.ok) reviewersList.value = await rRes.json()
      } catch (err) {
        console.error(err)
      }
    }

    const fetchTopics = async () => {
      try {
        const res = await fetch(`${backendURL}/api/topics`, { headers: requestHeaders() })
        if (res.ok) topics.value = await res.json()
      } catch (err) {
        console.error(err)
      }
    }

    const fetchSubmissions = async () => {
      try {
        const res = await fetch(`${backendURL}/api/submissions`, { headers: requestHeaders() })
        if (res.ok) submissions.value = await res.json()
      } catch (err) {
        console.error(err)
      }
    }

    const fetchDefenses = async () => {
      try {
        const res = await fetch(`${backendURL}/api/defenses`, { headers: requestHeaders() })
        if (res.ok) defenses.value = await res.json()
      } catch (err) {
        console.error(err)
      }
    }

    const fetchAssignments = async () => {
      try {
        const res = await fetch(`${backendURL}/api/assignments`, { headers: requestHeaders() })
        if (res.ok) assignments.value = await res.json()
      } catch (err) {
        console.error(err)
      }
    }

    const fetchStudentMilestones = async (studentID) => {
      try {
        const res = await fetch(`${backendURL}/api/students/${studentID}/milestones`, { headers: requestHeaders() })
        if (res.ok) studentMilestones.value = await res.json()
      } catch (err) {
        console.error(err)
      }
    }

    const fetchReports = async () => {
      try {
        const res = await fetch(`${backendURL}/api/reports`, { headers: requestHeaders() })
        if (res.ok) reportsData.value = await res.json()
      } catch (err) {
        console.error(err)
      }
    }

    // -------------------------------------------------------------
    // Core Actions
    // -------------------------------------------------------------
    const handleLogin = async () => {
      loading.value = true
      loginError.value = ''
      try {
        const res = await fetch(`${backendURL}/api/auth/login`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(loginForm)
        })
        const data = await res.json()
        if (res.ok) {
          token.value = data.token
          localStorage.setItem('token', data.token)
          currentUser.value = data.user
          loadWorkspaceData()
          showStatus('Authentication successful!')
        } else {
          loginError.value = data.error || 'Authentication failed'
        }
      } catch (err) {
        loginError.value = 'Failed to connect to backend server'
      } finally {
        loading.value = false
      }
    }

    const logout = () => {
      token.value = ''
      currentUser.value = null
      localStorage.removeItem('token')
      topics.value = []
      submissions.value = []
      defenses.value = []
      studentMilestones.value = []
    }

    const quickFill = (email) => {
      loginForm.email = email
      loginForm.password = 'password123'
    }

    // On-the-fly authenticating as different roles (extremely useful for grading & manual walkthroughs)
    const switchRole = async (roleName) => {
      let email = ''
      switch (roleName) {
        case 'student': email = 'student@aitu.edu.kz'; break
        case 'supervisor': email = 'supervisor@aitu.edu.kz'; break
        case 'reviewer': email = 'reviewer@aitu.edu.kz'; break
        case 'admin': email = 'admin@aitu.edu.kz'; break
      }

      loading.value = true
      try {
        const res = await fetch(`${backendURL}/api/auth/login`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ email, password: 'password123' })
        })
        const data = await res.json()
        if (res.ok) {
          token.value = data.token
          localStorage.setItem('token', data.token)
          currentUser.value = data.user
          activeTab.value = 'dashboard'
          loadWorkspaceData()
          showStatus(`Switched view to: ${currentUser.value.first_name} (${currentUser.value.role})`)
        } else {
          showError('Failed to switch session role')
        }
      } catch (err) {
        showError('Role switch failed: Backend unreachable')
      } finally {
        loading.value = false
      }
    }

    // Topics Action
    const createTopic = async () => {
      loading.value = true
      try {
        const res = await fetch(`${backendURL}/api/topics`, {
          method: 'POST',
          headers: requestHeaders(),
          body: JSON.stringify(topicForm)
        })
        if (res.ok) {
          showStatus('Thesis Topic created successfully!')
          showTopicForm.value = false
          topicForm.title = ''
          topicForm.description = ''
          fetchTopics()
        } else {
          const errData = await res.json()
          showError(errData.error || 'Failed to create topic')
        }
      } catch (err) {
        showError('Connection error')
      } finally {
        loading.value = false
      }
    }

    const claimTopic = async (id) => {
      try {
        const res = await fetch(`${backendURL}/api/topics/${id}/claim`, {
          method: 'POST',
          headers: requestHeaders()
        })
        if (res.ok) {
          showStatus('Requested topic claim successfully!')
          fetchTopics()
        } else {
          const errData = await res.json()
          showError(errData.error || 'Failed to claim topic')
        }
      } catch (err) {
        showError('Connection error')
      }
    }

    const approveTopic = async (id, approved) => {
      try {
        const res = await fetch(`${backendURL}/api/topics/${id}/approve`, {
          method: 'POST',
          headers: requestHeaders(),
          body: JSON.stringify({ approved })
        })
        if (res.ok) {
          showStatus(approved ? 'Approved Topic request!' : 'Rejected Topic Request')
          fetchTopics()
          fetchAssignments()
        } else {
          const errData = await res.json()
          showError(errData.error || 'Failed to handle approval')
        }
      } catch (err) {
        showError('Connection error')
      }
    }

    // Submissions & Files Action
    const handleFileChange = (e) => {
      uploadFile.value = e.target.files[0]
    }

    const uploadDocument = async () => {
      if (!uploadFile.value) {
        showError('Select a file first!')
        return
      }
      loading.value = true
      const formData = new FormData()
      formData.append('title', uploadForm.title)
      formData.append('file_type', uploadForm.file_type)
      formData.append('file', uploadFile.value)

      try {
        const res = await fetch(`${backendURL}/api/submissions`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token.value}`
            // Note: Don't set Content-Type header when using FormData; browser sets it automatically with Boundary details.
          },
          body: formData
        })
        if (res.ok) {
          showStatus('Document uploaded successfully!')
          showUploadForm.value = false
          uploadForm.title = ''
          uploadFile.value = null
          fetchSubmissions()
          fetchStudentMilestones(currentUser.value.id)
        } else {
          const errData = await res.json()
          showError(errData.error || 'Failed to upload document')
        }
      } catch (err) {
        showError('Connection error')
      } finally {
        loading.value = false
      }
    }

    const openReviewModal = (submission) => {
      reviewModalSub.value = submission
      reviewForm.submission_id = submission.id
      reviewForm.comments = ''
      reviewForm.score = null
      reviewForm.status = 'approved'
    }

    const submitReview = async () => {
      loading.value = true
      try {
        const res = await fetch(`${backendURL}/api/reviews`, {
          method: 'POST',
          headers: requestHeaders(),
          body: JSON.stringify(reviewForm)
        })
        if (res.ok) {
          showStatus('Review logged successfully!')
          reviewModalSub.value = null
          fetchSubmissions()
        } else {
          const errData = await res.json()
          showError(errData.error || 'Failed to submit review')
        }
      } catch (err) {
        showError('Connection error')
      } finally {
        loading.value = false
      }
    }

    // Defense Scheduling Action
    const scheduleDefense = async () => {
      loading.value = true
      try {
        const res = await fetch(`${backendURL}/api/defenses`, {
          method: 'POST',
          headers: requestHeaders(),
          body: JSON.stringify(defenseForm)
        })
        if (res.ok) {
          showStatus('Defense scheduled successfully!')
          showDefenseForm.value = false
          defenseForm.student_id = null
          defenseForm.defense_date = ''
          defenseForm.location = ''
          defenseForm.committee_members = ''
          fetchDefenses()
        } else {
          const errData = await res.json()
          showError(errData.error || 'Failed to schedule defense')
        }
      } catch (err) {
        showError('Connection error')
      } finally {
        loading.value = false
      }
    }

    const openGradingModal = (defense) => {
      gradingModalDefense.value = defense
      evaluationForm.defense_id = defense.id
      evaluationForm.score = null
      evaluationForm.comments = ''
    }

    const submitEvaluation = async () => {
      loading.value = true
      try {
        const res = await fetch(`${backendURL}/api/evaluations`, {
          method: 'POST',
          headers: requestHeaders(),
          body: JSON.stringify(evaluationForm)
        })
        if (res.ok) {
          showStatus('Evaluation score logged!')
          gradingModalDefense.value = null
          fetchDefenses()
        } else {
          const errData = await res.json()
          showError(errData.error || 'Failed to log score')
        }
      } catch (err) {
        showError('Connection error')
      } finally {
        loading.value = false
      }
    }

    // Admin pairing allocations
    const createAssignment = async () => {
      loading.value = true
      try {
        const res = await fetch(`${backendURL}/api/assignments`, {
          method: 'POST',
          headers: requestHeaders(),
          body: JSON.stringify(assignmentForm)
        })
        if (res.ok) {
          showStatus('Paired Student, Supervisor and Reviewer successfully!')
          assignmentForm.student_id = null
          assignmentForm.supervisor_id = null
          assignmentForm.reviewer_id = null
          fetchAssignments()
        } else {
          const errData = await res.json()
          showError(errData.error || 'Failed to create assignment')
        }
      } catch (err) {
        showError('Connection error')
      } finally {
        loading.value = false
      }
    }

    return {
      backendURL,
      token,
      currentUser,
      activeTab,
      loading,
      statusMessage,
      errorMessage,
      loginForm,
      loginError,
      topicForm,
      showTopicForm,
      uploadForm,
      showUploadForm,
      reviewForm,
      reviewModalSub,
      defenseForm,
      showDefenseForm,
      evaluationForm,
      gradingModalDefense,
      assignmentForm,
      topics,
      assignments,
      submissions,
      defenses,
      studentMilestones,
      reportsData,
      studentsList,
      supervisorsList,
      reviewersList,
      pendingTopics,
      mySupervisedAssignments,
      selectedStudentForMilestones,
      studentCompletionPercent,
      formatDate,
      formatDefenseDate,
      handleLogin,
      logout,
      quickFill,
      switchRole,
      createTopic,
      claimTopic,
      approveTopic,
      handleFileChange,
      uploadDocument,
      openReviewModal,
      submitReview,
      scheduleDefense,
      openGradingModal,
      submitEvaluation,
      createAssignment,
      fetchStudentMilestones
    }
  }
}
</script>
