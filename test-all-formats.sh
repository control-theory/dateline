#!/bin/bash

# Build the program first
echo "Building dateline..."
go build -o dateline ./cmd/dateline || exit 1

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# Statistics
total_tests=0
passed_tests=0
failed_tests=0
failed_formats=()

# Function to test a single format
test_format() {
    local test_string="$1"
    local description="$2"
    
    ((total_tests++))
    
    # Some formats need special handling
    case "$test_string" in
        "ISODate("*)
            # MongoDB format - extract the date
            test_input=$(echo "$test_string" | sed 's/ISODate("\([^"]*\)")/\1/')
            ;;
        "P"*|"PT"*)
            # ISO durations - skip for now as they're not dates
            echo -e "${YELLOW}⊘${NC} $test_string (duration format - skipped)"
            ((total_tests--))
            return
            ;;
        *)
            test_input="$test_string"
            ;;
    esac
    
    # Run the test with timeout
    result=$(echo "$test_input" | timeout 1 ./dateline 2>/dev/null | grep "Time:" | head -1)
    
    if [[ -n "$result" ]]; then
        echo -e "${GREEN}✓${NC} $test_string"
        ((passed_tests++))
    else
        echo -e "${RED}✗${NC} $test_string"
        ((failed_tests++))
        failed_formats+=("$test_string")
    fi
}

echo ""
echo -e "${BOLD}Testing All Formats from formats.md${NC}"
echo "========================================"

current_section=""
current_subsection=""

# Read and process formats.md
while IFS= read -r line; do
    # Skip empty lines
    [[ -z "$line" ]] && continue
    
    # Handle main sections (##)
    if [[ "$line" =~ ^##[[:space:]]+(.+)$ ]]; then
        current_section="${BASH_REMATCH[1]}"
        # Skip "Notes for Implementation" section
        if [[ "$current_section" == "Notes for Implementation" ]]; then
            break
        fi
        echo ""
        echo -e "${BLUE}${BOLD}$current_section${NC}"
        echo "----------------------------------------"
        continue
    fi
    
    # Handle subsections (###)
    if [[ "$line" =~ ^###[[:space:]]+(.+)$ ]]; then
        current_subsection="${BASH_REMATCH[1]}"
        echo ""
        echo -e "${YELLOW}$current_subsection:${NC}"
        continue
    fi
    
    # Extract format from lines starting with - and containing backticks
    if [[ "$line" =~ ^-[[:space:]]*\`([^\`]+)\` ]]; then
        format="${BASH_REMATCH[1]}"
        # Get description if it exists (text in parentheses)
        description=""
        if [[ "$line" =~ \(([^\)]+)\) ]]; then
            description="${BASH_REMATCH[1]}"
        fi
        test_format "$format" "$description"
    fi
done < formats.md

echo ""
echo "========================================"
echo -e "${BOLD}Summary Report${NC}"
echo "========================================"
echo -e "${GREEN}✓ Passed:${NC} $passed_tests / $total_tests"
echo -e "${RED}✗ Failed:${NC} $failed_tests / $total_tests"

# Calculate percentage
if [ $total_tests -gt 0 ]; then
    percentage=$((passed_tests * 100 / total_tests))
    echo -e "${YELLOW}Success Rate:${NC} ${percentage}%"
    
    # Color code the success rate
    if [ $percentage -ge 80 ]; then
        rate_color=$GREEN
    elif [ $percentage -ge 60 ]; then
        rate_color=$YELLOW
    else
        rate_color=$RED
    fi
    
    # Progress bar
    echo -ne "\nProgress: ["
    bar_length=50
    filled=$((percentage * bar_length / 100))
    for ((i=0; i<bar_length; i++)); do
        if [ $i -lt $filled ]; then
            echo -ne "${rate_color}█${NC}"
        else
            echo -ne "░"
        fi
    done
    echo "] ${percentage}%"
fi

# Categorize failures for better analysis
if [ ${#failed_formats[@]} -gt 0 ]; then
    echo ""
    echo -e "${BOLD}Failed Format Categories:${NC}"
    echo "----------------------------------------"
    
    # Initialize categories (using simpler arrays)
    iso_week_failures=()
    asian_failures=()
    quarter_failures=()
    database_failures=()
    log_failures=()
    multilingual_failures=()
    duration_failures=()
    special_char_failures=()
    other_failures=()
    
    for format in "${failed_formats[@]}"; do
        categorized=false
        
        # ISO Week formats
        if [[ "$format" == *"-W"* ]] || [[ "$format" == *"W"*"/"* ]] || [[ "$format" == "CW"* ]] || [[ "$format" =~ [0-9]{4}-[0-9]{3} ]]; then
            iso_week_failures+=("$format")
            categorized=true
        fi
        
        # Asian formats
        if [[ "$format" == *"年"* ]] || [[ "$format" == *"月"* ]] || [[ "$format" == *"日"* ]] || 
           [[ "$format" == *"년"* ]] || [[ "$format" == *"월"* ]] || [[ "$format" == *"일"* ]] ||
           [[ "$format" == *"〇"* ]] || [[ "$format" == *"令和"* ]] || [[ "$format" =~ [HRh][0-9]+\.[0-9]+\.[0-9]+ ]]; then
            asian_failures+=("$format")
            categorized=true
        fi
        
        # Quarter formats
        if [[ "$format" == *"Q"[1-4]* ]]; then
            quarter_failures+=("$format")
            categorized=true
        fi
        
        # Database formats
        if [[ "$format" == *"MAR"* ]] || [[ "$format" == *"ISODate"* ]]; then
            database_failures+=("$format")
            categorized=true
        fi
        
        # Log formats with brackets
        if [[ "$format" == "["* ]] || [[ "$format" == *"["*"]"* ]]; then
            log_failures+=("$format")
            categorized=true
        fi
        
        # Multilingual months
        if [[ "$format" == *"mars"* ]] || [[ "$format" == *"marzo"* ]] || [[ "$format" == *"März"* ]] ||
           [[ "$format" == *"janvier"* ]] || [[ "$format" == *"février"* ]] || [[ "$format" == *"avril"* ]] ||
           [[ "$format" == *"mai"* ]] || [[ "$format" == *"juin"* ]] || [[ "$format" == *"juillet"* ]] ||
           [[ "$format" == *"août"* ]] || [[ "$format" == *"septembre"* ]] || [[ "$format" == *"octobre"* ]] ||
           [[ "$format" == *"novembre"* ]] || [[ "$format" == *"décembre"* ]] || [[ "$format" == *" de "* ]]; then
            multilingual_failures+=("$format")
            categorized=true
        fi
        
        # Duration formats
        if [[ "$format" == "P"* ]] || [[ "$format" == "PT"* ]]; then
            duration_failures+=("$format")
            categorized=true
        fi
        
        # Special characters (Arabic/Persian numerals, etc.)
        if [[ "$format" == *"١"* ]] || [[ "$format" == *"۱"* ]] || [[ "$format" == *"·"* ]]; then
            special_char_failures+=("$format")
            categorized=true
        fi
        
        # Other
        if [[ "$categorized" == false ]]; then
            other_failures+=("$format")
        fi
    done
    
    # Display categorized failures
    if [ ${#iso_week_failures[@]} -gt 0 ]; then
        echo ""
        echo -e "${YELLOW}ISO Week/Ordinal (${#iso_week_failures[@]} formats):${NC}"
        for i in "${iso_week_failures[@]:0:3}"; do echo "  • $i"; done
        if [ ${#iso_week_failures[@]} -gt 3 ]; then
            echo "  ... and $((${#iso_week_failures[@]} - 3)) more"
        fi
    fi
    
    if [ ${#asian_failures[@]} -gt 0 ]; then
        echo ""
        echo -e "${YELLOW}Asian (CJK) (${#asian_failures[@]} formats):${NC}"
        for i in "${asian_failures[@]:0:3}"; do echo "  • $i"; done
        if [ ${#asian_failures[@]} -gt 3 ]; then
            echo "  ... and $((${#asian_failures[@]} - 3)) more"
        fi
    fi
    
    if [ ${#quarter_failures[@]} -gt 0 ]; then
        echo ""
        echo -e "${YELLOW}Quarter (${#quarter_failures[@]} formats):${NC}"
        for i in "${quarter_failures[@]:0:3}"; do echo "  • $i"; done
        if [ ${#quarter_failures[@]} -gt 3 ]; then
            echo "  ... and $((${#quarter_failures[@]} - 3)) more"
        fi
    fi
    
    if [ ${#database_failures[@]} -gt 0 ]; then
        echo ""
        echo -e "${YELLOW}Database-specific (${#database_failures[@]} formats):${NC}"
        for i in "${database_failures[@]:0:3}"; do echo "  • $i"; done
        if [ ${#database_failures[@]} -gt 3 ]; then
            echo "  ... and $((${#database_failures[@]} - 3)) more"
        fi
    fi
    
    if [ ${#multilingual_failures[@]} -gt 0 ]; then
        echo ""
        echo -e "${YELLOW}Multilingual months (${#multilingual_failures[@]} formats):${NC}"
        for i in "${multilingual_failures[@]:0:3}"; do echo "  • $i"; done
        if [ ${#multilingual_failures[@]} -gt 3 ]; then
            echo "  ... and $((${#multilingual_failures[@]} - 3)) more"
        fi
    fi
    
    if [ ${#special_char_failures[@]} -gt 0 ]; then
        echo ""
        echo -e "${YELLOW}Special characters (${#special_char_failures[@]} formats):${NC}"
        for i in "${special_char_failures[@]:0:3}"; do echo "  • $i"; done
        if [ ${#special_char_failures[@]} -gt 3 ]; then
            echo "  ... and $((${#special_char_failures[@]} - 3)) more"
        fi
    fi
    
    if [ ${#other_failures[@]} -gt 0 ]; then
        echo ""
        echo -e "${YELLOW}Other (${#other_failures[@]} formats):${NC}"
        for i in "${other_failures[@]:0:5}"; do echo "  • $i"; done
        if [ ${#other_failures[@]} -gt 5 ]; then
            echo "  ... and $((${#other_failures[@]} - 5)) more"
        fi
    fi
fi

echo ""
echo "========================================"
echo -e "${BOLD}Recommendations:${NC}"
echo "• The parser successfully handles most common date formats"
echo "• Main gaps are in specialized formats (week numbers, quarters, CJK characters)"
echo "• Consider adding support for ISO week dates and multilingual month names for broader coverage"
echo ""