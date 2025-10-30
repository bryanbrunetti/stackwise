/* Stackwise - Main JavaScript Application */

// Global application state
const Stackwise = {
    initialized: false,
    isDevelopment: window.location.hostname === 'localhost',

    // Initialize the application
    init() {
        if (this.initialized) return;

        console.log('🚀 Initializing Stackwise...');

        this.setupEventListeners();
        this.initializeComponents();
        this.setupUtilities();

        this.initialized = true;
        console.log('✅ Stackwise initialized successfully');
    },

    // Setup global event listeners
    setupEventListeners() {
        // Handle navigation clicks
        document.addEventListener('click', (e) => {
            if (e.target.matches('[data-navigate]')) {
                e.preventDefault();
                window.location.href = e.target.dataset.navigate;
            }
        });

        // Handle form submissions with loading states
        document.addEventListener('submit', (e) => {
            const form = e.target;
            if (form.matches('[data-loading]')) {
                this.showFormLoading(form);
            }
        });

        // Handle keyboard shortcuts
        document.addEventListener('keydown', (e) => {
            this.handleKeyboardShortcuts(e);
        });

        // Handle window resize
        window.addEventListener('resize', this.debounce(() => {
            this.handleResize();
        }, 250));

        // Handle page visibility changes
        document.addEventListener('visibilitychange', () => {
            this.handleVisibilityChange();
        });
    },

    // Initialize UI components
    initializeComponents() {
        // Initialize tooltips
        this.initializeTooltips();

        // Initialize popovers
        this.initializePopovers();

        // Initialize auto-dismiss alerts
        this.initializeAlerts();

        // Initialize form enhancements
        this.initializeFormEnhancements();

        // Initialize smooth scrolling
        this.initializeSmoothScrolling();
    },

    // Setup utility functions
    setupUtilities() {
        // Add utility classes for animations
        this.setupAnimations();

        // Setup clipboard functionality
        this.setupClipboard();

        // Setup file upload helpers
        this.setupFileUpload();
    },

    // Handle keyboard shortcuts
    handleKeyboardShortcuts(e) {
        // Escape key to close modals
        if (e.key === 'Escape') {
            const openModal = document.querySelector('.modal.show');
            if (openModal) {
                const modal = bootstrap.Modal.getInstance(openModal);
                if (modal) modal.hide();
            }
        }

        // Ctrl/Cmd + K for search (if implemented)
        if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
            e.preventDefault();
            const searchInput = document.querySelector('[data-search]');
            if (searchInput) {
                searchInput.focus();
            }
        }

        // Alt + H for home
        if (e.altKey && e.key === 'h') {
            e.preventDefault();
            window.location.href = '/';
        }

        // Alt + A for admin
        if (e.altKey && e.key === 'a') {
            e.preventDefault();
            window.location.href = '/admin';
        }
    },

    // Handle window resize
    handleResize() {
        // Update mobile menu states
        const navbar = document.querySelector('.navbar');
        if (navbar && window.innerWidth > 992) {
            const collapse = navbar.querySelector('.navbar-collapse');
            if (collapse && collapse.classList.contains('show')) {
                bootstrap.Collapse.getInstance(collapse)?.hide();
            }
        }

        // Update chart sizes if they exist
        if (window.Chart && Chart.instances) {
            Chart.instances.forEach(chart => {
                if (chart && typeof chart.resize === 'function') {
                    chart.resize();
                }
            });
        }
    },

    // Handle page visibility changes
    handleVisibilityChange() {
        if (document.hidden) {
            console.log('📱 Page hidden - pausing updates');
        } else {
            console.log('👁️  Page visible - resuming updates');
            // Trigger any refresh logic here
            const event = new CustomEvent('pageVisible');
            document.dispatchEvent(event);
        }
    },

    // Initialize tooltips
    initializeTooltips() {
        const tooltipTriggerList = [].slice.call(document.querySelectorAll('[data-bs-toggle="tooltip"]'));
        tooltipTriggerList.map(tooltipTriggerEl => new bootstrap.Tooltip(tooltipTriggerEl));
    },

    // Initialize popovers
    initializePopovers() {
        const popoverTriggerList = [].slice.call(document.querySelectorAll('[data-bs-toggle="popover"]'));
        popoverTriggerList.map(popoverTriggerEl => new bootstrap.Popover(popoverTriggerEl));
    },

    // Initialize auto-dismiss alerts
    initializeAlerts() {
        const alerts = document.querySelectorAll('.alert[data-auto-dismiss]');
        alerts.forEach(alert => {
            const delay = parseInt(alert.dataset.autoDismiss) || 5000;
            setTimeout(() => {
                const bsAlert = new bootstrap.Alert(alert);
                bsAlert.close();
            }, delay);
        });
    },

    // Initialize form enhancements
    initializeFormEnhancements() {
        // Auto-focus first input in modals
        document.addEventListener('shown.bs.modal', (e) => {
            const firstInput = e.target.querySelector('input, textarea, select');
            if (firstInput && !firstInput.disabled) {
                firstInput.focus();
            }
        });

        // Character counters for textareas
        const textareas = document.querySelectorAll('textarea[data-max-length]');
        textareas.forEach(textarea => {
            this.addCharacterCounter(textarea);
        });

        // File input enhancements
        const fileInputs = document.querySelectorAll('input[type="file"]');
        fileInputs.forEach(input => {
            this.enhanceFileInput(input);
        });
    },

    // Initialize smooth scrolling
    initializeSmoothScrolling() {
        const anchors = document.querySelectorAll('a[href^="#"]');
        anchors.forEach(anchor => {
            anchor.addEventListener('click', (e) => {
                const target = document.querySelector(anchor.getAttribute('href'));
                if (target) {
                    e.preventDefault();
                    target.scrollIntoView({
                        behavior: 'smooth',
                        block: 'start'
                    });
                }
            });
        });
    },

    // Setup animations
    setupAnimations() {
        // Intersection Observer for fade-in animations
        const observerOptions = {
            threshold: 0.1,
            rootMargin: '0px 0px -50px 0px'
        };

        const observer = new IntersectionObserver((entries) => {
            entries.forEach(entry => {
                if (entry.isIntersecting) {
                    entry.target.classList.add('animate-fade-in-up');
                    observer.unobserve(entry.target);
                }
            });
        }, observerOptions);

        // Observe elements with animation classes
        const animatedElements = document.querySelectorAll('[data-animate]');
        animatedElements.forEach(el => observer.observe(el));
    },

    // Setup clipboard functionality
    setupClipboard() {
        const clipboardButtons = document.querySelectorAll('[data-clipboard]');
        clipboardButtons.forEach(button => {
            button.addEventListener('click', async (e) => {
                e.preventDefault();
                const text = button.dataset.clipboard || button.textContent;

                try {
                    await navigator.clipboard.writeText(text);
                    this.showToast('Copied to clipboard!', 'success');
                } catch (err) {
                    this.fallbackCopyToClipboard(text);
                }
            });
        });
    },

    // Setup file upload helpers
    setupFileUpload() {
        const uploadAreas = document.querySelectorAll('[data-upload-area]');
        uploadAreas.forEach(area => {
            this.setupDragAndDrop(area);
        });
    },

    // Add character counter to textarea
    addCharacterCounter(textarea) {
        const maxLength = parseInt(textarea.dataset.maxLength);
        const counter = document.createElement('small');
        counter.className = 'text-muted character-counter';

        const updateCounter = () => {
            const remaining = maxLength - textarea.value.length;
            counter.textContent = `${remaining} characters remaining`;
            counter.className = `character-counter ${remaining < 10 ? 'text-danger' : 'text-muted'}`;
        };

        textarea.addEventListener('input', updateCounter);
        textarea.parentNode.insertBefore(counter, textarea.nextSibling);
        updateCounter();
    },

    // Enhance file input
    enhanceFileInput(input) {
        const wrapper = document.createElement('div');
        wrapper.className = 'file-input-wrapper';

        const label = document.createElement('label');
        label.className = 'file-input-label btn btn-outline-primary';
        label.textContent = 'Choose File';
        label.setAttribute('for', input.id);

        const feedback = document.createElement('span');
        feedback.className = 'file-input-feedback text-muted ms-2';
        feedback.textContent = 'No file selected';

        input.addEventListener('change', (e) => {
            if (e.target.files.length > 0) {
                feedback.textContent = e.target.files[0].name;
                feedback.className = 'file-input-feedback text-success ms-2';
            } else {
                feedback.textContent = 'No file selected';
                feedback.className = 'file-input-feedback text-muted ms-2';
            }
        });

        input.style.display = 'none';
        input.parentNode.insertBefore(wrapper, input);
        wrapper.appendChild(label);
        wrapper.appendChild(feedback);
        wrapper.appendChild(input);
    },

    // Setup drag and drop
    setupDragAndDrop(area) {
        const input = area.querySelector('input[type="file"]');
        if (!input) return;

        ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(eventName => {
            area.addEventListener(eventName, this.preventDefaults, false);
        });

        ['dragenter', 'dragover'].forEach(eventName => {
            area.addEventListener(eventName, () => area.classList.add('drag-over'), false);
        });

        ['dragleave', 'drop'].forEach(eventName => {
            area.addEventListener(eventName, () => area.classList.remove('drag-over'), false);
        });

        area.addEventListener('drop', (e) => {
            const files = e.dataTransfer.files;
            input.files = files;

            // Trigger change event
            const changeEvent = new Event('change', { bubbles: true });
            input.dispatchEvent(changeEvent);
        });
    },

    // Prevent default drag behaviors
    preventDefaults(e) {
        e.preventDefault();
        e.stopPropagation();
    },

    // Show form loading state
    showFormLoading(form) {
        const submitBtn = form.querySelector('button[type="submit"]');
        if (submitBtn) {
            submitBtn.disabled = true;
            submitBtn.innerHTML = '<span class="spinner-border spinner-border-sm me-2"></span>Loading...';
        }

        // Re-enable after 10 seconds as fallback
        setTimeout(() => {
            if (submitBtn) {
                submitBtn.disabled = false;
                submitBtn.innerHTML = submitBtn.dataset.originalText || 'Submit';
            }
        }, 10000);
    },

    // Show toast notification
    showToast(message, type = 'info', duration = 3000) {
        // Create toast container if it doesn't exist
        let container = document.querySelector('.toast-container');
        if (!container) {
            container = document.createElement('div');
            container.className = 'toast-container position-fixed top-0 end-0 p-3';
            container.style.zIndex = '9999';
            document.body.appendChild(container);
        }

        // Create toast element
        const toast = document.createElement('div');
        toast.className = `toast align-items-center text-bg-${type} border-0`;
        toast.setAttribute('role', 'alert');
        toast.innerHTML = `
            <div class="d-flex">
                <div class="toast-body">
                    <i class="fas fa-${this.getToastIcon(type)} me-2"></i>
                    ${message}
                </div>
                <button type="button" class="btn-close btn-close-white me-2 m-auto" data-bs-dismiss="toast"></button>
            </div>
        `;

        container.appendChild(toast);

        // Show toast
        const bsToast = new bootstrap.Toast(toast, { delay: duration });
        bsToast.show();

        // Remove from DOM after hiding
        toast.addEventListener('hidden.bs.toast', () => {
            toast.remove();
        });
    },

    // Get appropriate icon for toast type
    getToastIcon(type) {
        const icons = {
            success: 'check-circle',
            error: 'exclamation-triangle',
            warning: 'exclamation-triangle',
            info: 'info-circle',
            primary: 'info-circle'
        };
        return icons[type] || 'info-circle';
    },

    // Fallback copy to clipboard
    fallbackCopyToClipboard(text) {
        const textArea = document.createElement('textarea');
        textArea.value = text;
        textArea.style.position = 'fixed';
        textArea.style.left = '-999999px';
        textArea.style.top = '-999999px';
        document.body.appendChild(textArea);
        textArea.focus();
        textArea.select();

        try {
            document.execCommand('copy');
            this.showToast('Copied to clipboard!', 'success');
        } catch (err) {
            this.showToast('Failed to copy to clipboard', 'error');
        }

        document.body.removeChild(textArea);
    },

    // Debounce utility function
    debounce(func, wait, immediate) {
        let timeout;
        return function executedFunction() {
            const context = this;
            const args = arguments;
            const later = function() {
                timeout = null;
                if (!immediate) func.apply(context, args);
            };
            const callNow = immediate && !timeout;
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
            if (callNow) func.apply(context, args);
        };
    },

    // Throttle utility function
    throttle(func, limit) {
        let inThrottle;
        return function() {
            const args = arguments;
            const context = this;
            if (!inThrottle) {
                func.apply(context, args);
                inThrottle = true;
                setTimeout(() => inThrottle = false, limit);
            }
        };
    },

    // Format number with commas
    formatNumber(num) {
        return num.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
    },

    // Format date
    formatDate(date, options = {}) {
        const defaults = {
            year: 'numeric',
            month: 'short',
            day: 'numeric'
        };
        return new Date(date).toLocaleDateString('en-US', {...defaults, ...options});
    },

    // Validate email
    isValidEmail(email) {
        const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        return emailRegex.test(email);
    },

    // Get URL parameters
    getUrlParams() {
        const params = new URLSearchParams(window.location.search);
        const result = {};
        for (const [key, value] of params) {
            result[key] = value;
        }
        return result;
    },

    // Show loading overlay
    showLoadingOverlay(message = 'Loading...') {
        const overlay = document.createElement('div');
        overlay.className = 'loading-overlay';
        overlay.innerHTML = `
            <div class="loading-spinner">
                <div class="spinner-border text-primary" role="status">
                    <span class="visually-hidden">Loading...</span>
                </div>
                <div class="mt-3">${message}</div>
            </div>
        `;
        overlay.id = 'stackwise-loading';
        document.body.appendChild(overlay);
    },

    // Hide loading overlay
    hideLoadingOverlay() {
        const overlay = document.getElementById('stackwise-loading');
        if (overlay) {
            overlay.remove();
        }
    },

    // API request helper
    async apiRequest(url, options = {}) {
        const defaults = {
            headers: {
                'Content-Type': 'application/json',
            }
        };

        const config = { ...defaults, ...options };

        try {
            const response = await fetch(url, config);

            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }

            const data = await response.json();
            return data;
        } catch (error) {
            console.error('API Request failed:', error);
            this.showToast(`Request failed: ${error.message}`, 'error');
            throw error;
        }
    }
};

// Initialize when DOM is ready
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', () => Stackwise.init());
} else {
    Stackwise.init();
}

// Make Stackwise globally available
window.Stackwise = Stackwise;

// Export for module usage
if (typeof module !== 'undefined' && module.exports) {
    module.exports = Stackwise;
}
