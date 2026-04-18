/**
 * SoulForge Digital Twin Engine Frontend Controller
 * Main JavaScript controller for the frontend application
 */

class SoulForgeController {
  constructor() {
    this.baseURL = '/api/v1';
    this.apiKey = localStorage.getItem('soulforge_api_key') || null;
    this.initializeEventListeners();
    this.initializeDashboard();
  }

  initializeEventListeners() {
    // Refresh data when refresh button is clicked
    const refreshButton = document.getElementById('refresh-data');
    if (refreshButton) {
      refreshButton.addEventListener('click', () => {
        this.refreshAllData();
      });
    }
  }

  async initializeDashboard() {
    try {
      await this.loadDashboardData();
      await this.renderDeviceStatus();
      await this.renderTelemetryCharts();
    } catch (err) {
      console.error('Error initializing dashboard:', err);
      showMessage('初始化看板时出错', 'error');
    }
  }

  async fetchData(endpoint) {
    const headers = {
      'Content-Type': 'application/json'
    };

    if (this.apiKey) {
      headers['Authorization'] = `Bearer ${this.apiKey}`;
    }

    try {
      const response = await fetch(`${this.baseURL}${endpoint}`, {
        method: 'GET',
        headers: headers
      });

      if (!response.ok) {
        throw new Error(`HTTP error! Status: ${response.status}`);
      }

      return await response.json();
    } catch (err) {
      console.error('Fetch error:', err);
      throw err;
    }
  }

  async loadDashboardData() {
    try {
      const data = await this.fetchData('/dashboard/data');
      
      if (data.success && data.data) {
        document.getElementById('active-devices').textContent = data.data.summary.totalActiveDevices || '0';
        document.getElementById('total-points').textContent = data.data.summary.totalDataPoints || '0';
      }
    } catch (err) {
      console.error('Error loading dashboard data:', err);
    }
  }

  async renderDeviceStatus() {
    try {
      const devicesData = await this.fetchData('/devices');
      
      if (devicesData.success && devicesData.data && Array.isArray(devicesData.data)) {
        this.updateDeviceStatusUI(devicesData.data);
      }
    } catch (err) {
      console.error('Error rendering device status:', err);
    }
  }

  updateDeviceStatusUI(devices) {
    const statusContainer = document.getElementById('device-status-list');
    if (!statusContainer) return;

    statusContainer.innerHTML = ''; // Clear existing list

    devices.forEach(device => {
      const deviceEl = document.createElement('div');
      deviceEl.className = 'card';
      deviceEl.innerHTML = `
        <div class="clearfix">
          <span class="pull-right">
            <span class="status-indicator ${device.status === 'online' ? 'status-online' : 'status-offline'}"></span>
            ${device.status.charAt(0).toUpperCase() + device.status.slice(1)}
          </span>
          <h4>${device.name}</h4>
          <p><strong>Type:</strong> ${device.type}</p>
          <p><strong>ID:</strong> ${device.id}</p>
          <p><strong>Last Seen:</strong> ${device.lastSeen || 'Never'}</p>
        </div>
      `;
      statusContainer.appendChild(deviceEl);
    });
    
    // Only show limited devices initially, others can be shown with a 'more' button
    if (devices.length > 6) {
      // Hide extra devices by default
      for (let i = 6; i < statusContainer.children.length; i++) {
        statusContainer.children[i].classList.add('hidden');
      }
      
      // Add "Show More" button
      const buttonContainer = document.createElement('div');
      buttonContainer.className = 'text-center';
      buttonContainer.innerHTML = '<button id="show-more-devices" class="btn btn-secondary">显示更多设备</button>';
      statusContainer.parentNode.appendChild(buttonContainer);
      
      document.getElementById('show-more-devices').addEventListener('click', () => {
        for (let i = 6; i < statusContainer.children.length; i++) {
          statusContainer.children[i].classList.remove('hidden');
        }
        buttonContainer.remove();
      });
    }
  }

  async renderTelemetryCharts() {
    try {
      // Fetch telemetry data
      const data = await this.fetchData('/dashboard/data');
      
      if (data.success && data.data.timeSeries) {
        // Render chart for the first series as demo
        if (data.data.timeSeries && data.data.timeSeries.length > 0) {
          this.createTimeSeriesChart('telemetry-chart', data.data.timeSeries[0]);
        }
      }
    } catch (err) {
      console.error('Error rendering charts:', err);
    }
  }

  createTimeSeriesChart(chartId, seriesData) {
    const ctx = document.getElementById(chartId);
    if (!ctx) return;

    // Prepare chart data
    const labels = seriesData.dataset.map(d => new Date(d.timestamp).toLocaleString());
    const values = seriesData.dataset.map(d => d.value);

    // Create chart
    new Chart(ctx, {
      type: 'line',
      data: {
        labels: labels,
        datasets: [{
          label: seriesData.metric,
          data: values,
          borderColor: '#3498db',
          backgroundColor: 'rgba(52, 152, 219, 0.1)',
          fill: true,
          tension: 0.3
        }]
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        scales: {
          y: {
            beginAtZero: false
          }
        }
      }
    });
  }

  async refreshAllData() {
    await this.loadDashboardData();
    await this.renderDeviceStatus();
    this.renderTelemetryCharts();
    showMessage('数据刷新完成');
  }
}

function showMessage(message, type = 'info') {
  // Simple message display function
  const msgElement = document.createElement('div');
  msgElement.className = `alert alert-${type}`;
  msgElement.style.cssText = `
    position: fixed;
    top: 20px;
    right: 20px;
    padding: 15px 20px;
    background-color: #${type === 'error' ? 'e74c3c' : type === 'success' ? '2ecc71' : '3498db'};
    color: white;
    border-radius: 4px;
    z-index: 10000;
    box-shadow: 0 4px 8px rgba(0,0,0,0.2);
  `;
  msgElement.textContent = message;
  
  document.body.appendChild(msgElement);
  
 // Auto remove after 3 seconds
  setTimeout(() => {
    document.body.removeChild(msgElement);
  }, 3000);
}

// Initialize controller when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
  new SoulForgeController();
});